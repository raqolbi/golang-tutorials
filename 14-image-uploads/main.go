package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ===== IMAGE UPLOAD CONFIG =====

const (
	uploadDir       = "./uploads"
	maxFileSize     = 50 * 1024 * 1024 // 50MB
	maxFileSizeMB   = 50
)

var allowedTypes = map[string]bool{
	"image/jpeg":  true,
	"image/jpg":   true,
	"image/png":   true,
	"image/webp":  true,
	"image/gif":   true,
}

// ===== DATA MODELS =====

type UploadResponse struct {
	Status    string      `json:"status"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
	Error     string      `json:"error,omitempty"`
}

type ImageMetadata struct {
	Filename    string    `json:"filename"`
	ContentType string    `json:"content_type"`
	Size        int64     `json:"size"`
	Path        string    `json:"path"`
	URL         string    `json:"url"`
	UploadedAt  time.Time `json:"uploaded_at"`
}

// ===== UTILITY FUNCTIONS =====

func init() {
	// Create uploads directory if it doesn't exist
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		log.Fatal("Failed to create uploads directory:", err)
	}
}

func respondJSON(w http.ResponseWriter, statusCode int, response UploadResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
}

func isValidImageType(contentType string) bool {
	return allowedTypes[contentType]
}

func generateFilename(originalName, ext string) string {
	// Remove spaces and special characters, use timestamp for uniqueness
	timestamp := time.Now().UnixNano() / 1e6
	return fmt.Sprintf("%d_%s%s", timestamp, strings.ReplaceAll(originalName, " ", "_"), ext)
}

func getFileExtension(filename string) string {
	ext := filepath.Ext(filename)
	if ext == "" {
		ext = ".bin"
	}
	return ext
}

// ===== UPLOAD HANDLERS =====

// POST /api/upload/base64 - Upload image as base64 string
func uploadBase64Handler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondJSON(w, http.StatusMethodNotAllowed, UploadResponse{
			Status: "error",
			Error:  "Method not allowed, use POST",
		})
		return
	}

	// Parse JSON request
	var requestBody struct {
		Base64 string `json:"base64"`
		Name   string `json:"name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
		respondJSON(w, http.StatusBadRequest, UploadResponse{
			Status: "error",
			Error:  "Invalid JSON: " + err.Error(),
		})
		return
	}

	// Validate input
	if requestBody.Base64 == "" {
		respondJSON(w, http.StatusBadRequest, UploadResponse{
			Status: "error",
			Error:  "base64 field is required",
		})
		return
	}

	if requestBody.Name == "" {
		requestBody.Name = "image"
	}

	// Decode base64
	imageData, err := base64.StdEncoding.DecodeString(requestBody.Base64)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, UploadResponse{
			Status: "error",
			Error:  "Invalid base64: " + err.Error(),
		})
		return
	}

	// Check file size
	if int64(len(imageData)) > maxFileSize {
		respondJSON(w, http.StatusBadRequest, UploadResponse{
			Status: "error",
			Error:  fmt.Sprintf("File size exceeds maximum of %dMB", maxFileSizeMB),
		})
		return
	}

	// Detect content type from file header
	contentType := detectContentType(imageData)
	if !isValidImageType(contentType) {
		respondJSON(w, http.StatusBadRequest, UploadResponse{
			Status: "error",
			Error:  fmt.Sprintf("Invalid image type. Allowed: %v", getAllowedTypes()),
		})
		return
	}

	// Save file
	ext := getExtensionFromMIME(contentType)
	filename := generateFilename(requestBody.Name, ext)
	filepath := filepath.Join(uploadDir, filename)

	if err := os.WriteFile(filepath, imageData, 0644); err != nil {
		respondJSON(w, http.StatusInternalServerError, UploadResponse{
			Status: "error",
			Error:  "Failed to save file: " + err.Error(),
		})
		return
	}

	metadata := ImageMetadata{
		Filename:    filename,
		ContentType: contentType,
		Size:        int64(len(imageData)),
		Path:        filepath,
		URL:         fmt.Sprintf("/api/uploads/%s", filename),
		UploadedAt:  time.Now(),
	}

	respondJSON(w, http.StatusCreated, UploadResponse{
		Status:  "success",
		Message: "Image uploaded successfully (base64)",
		Data:    metadata,
	})
}

// POST /api/upload/binary - Upload raw binary image data
func uploadBinaryHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondJSON(w, http.StatusMethodNotAllowed, UploadResponse{
			Status: "error",
			Error:  "Method not allowed, use POST",
		})
		return
	}

	// Get filename from query parameter
	filename := r.URL.Query().Get("name")
	if filename == "" {
		filename = "image"
	}

	// Read raw body
	imageData, err := io.ReadAll(r.Body)
	defer r.Body.Close()

	if err != nil {
		respondJSON(w, http.StatusBadRequest, UploadResponse{
			Status: "error",
			Error:  "Failed to read body: " + err.Error(),
		})
		return
	}

	// Check file size
	if int64(len(imageData)) > maxFileSize {
		respondJSON(w, http.StatusBadRequest, UploadResponse{
			Status: "error",
			Error:  fmt.Sprintf("File size exceeds maximum of %dMB", maxFileSizeMB),
		})
		return
	}

	// Detect content type
	contentType := detectContentType(imageData)
	if !isValidImageType(contentType) {
		respondJSON(w, http.StatusBadRequest, UploadResponse{
			Status: "error",
			Error:  fmt.Sprintf("Invalid image type. Allowed: %v", getAllowedTypes()),
		})
		return
	}

	// Save file
	ext := getExtensionFromMIME(contentType)
	newFilename := generateFilename(filename, ext)
	filepath := filepath.Join(uploadDir, newFilename)

	if err := os.WriteFile(filepath, imageData, 0644); err != nil {
		respondJSON(w, http.StatusInternalServerError, UploadResponse{
			Status: "error",
			Error:  "Failed to save file: " + err.Error(),
		})
		return
	}

	metadata := ImageMetadata{
		Filename:    newFilename,
		ContentType: contentType,
		Size:        int64(len(imageData)),
		Path:        filepath,
		URL:         fmt.Sprintf("/api/uploads/%s", newFilename),
		UploadedAt:  time.Now(),
	}

	respondJSON(w, http.StatusCreated, UploadResponse{
		Status:  "success",
		Message: "Image uploaded successfully (binary)",
		Data:    metadata,
	})
}

// POST /api/upload/multipart - Upload via multipart/form-data
func uploadMultipartHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondJSON(w, http.StatusMethodNotAllowed, UploadResponse{
			Status: "error",
			Error:  "Method not allowed, use POST",
		})
		return
	}

	// Parse multipart form with max 50MB
	if err := r.ParseMultipartForm(maxFileSize); err != nil {
		respondJSON(w, http.StatusBadRequest, UploadResponse{
			Status: "error",
			Error:  "Failed to parse multipart form: " + err.Error(),
		})
		return
	}

	// Get file from form
	file, handler, err := r.FormFile("file")
	if err != nil {
		respondJSON(w, http.StatusBadRequest, UploadResponse{
			Status: "error",
			Error:  "No file uploaded (use field name 'file'): " + err.Error(),
		})
		return
	}
	defer file.Close()

	// Read file data
	imageData, err := io.ReadAll(file)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, UploadResponse{
			Status: "error",
			Error:  "Failed to read file: " + err.Error(),
		})
		return
	}

	// Check file size
	if int64(len(imageData)) > maxFileSize {
		respondJSON(w, http.StatusBadRequest, UploadResponse{
			Status: "error",
			Error:  fmt.Sprintf("File size exceeds maximum of %dMB", maxFileSizeMB),
		})
		return
	}

	// Detect and validate content type
	contentType := detectContentType(imageData)
	if !isValidImageType(contentType) {
		respondJSON(w, http.StatusBadRequest, UploadResponse{
			Status: "error",
			Error:  fmt.Sprintf("Invalid image type. Allowed: %v", getAllowedTypes()),
		})
		return
	}

	// Generate safe filename
	ext := getExtensionFromMIME(contentType)
	name := strings.TrimSuffix(handler.Filename, filepath.Ext(handler.Filename))
	newFilename := generateFilename(name, ext)
	filepath := filepath.Join(uploadDir, newFilename)

	// Save file
	if err := os.WriteFile(filepath, imageData, 0644); err != nil {
		respondJSON(w, http.StatusInternalServerError, UploadResponse{
			Status: "error",
			Error:  "Failed to save file: " + err.Error(),
		})
		return
	}

	metadata := ImageMetadata{
		Filename:    newFilename,
		ContentType: contentType,
		Size:        int64(len(imageData)),
		Path:        filepath,
		URL:         fmt.Sprintf("/api/uploads/%s", newFilename),
		UploadedAt:  time.Now(),
	}

	respondJSON(w, http.StatusCreated, UploadResponse{
		Status:  "success",
		Message: "Image uploaded successfully (multipart)",
		Data:    metadata,
	})
}

// GET /api/uploads/:filename - Serve uploaded image
func serveImageHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract filename from path
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}

	filename := parts[3]

	// Prevent directory traversal
	if strings.Contains(filename, "..") || strings.Contains(filename, "/") {
		http.Error(w, "Invalid filename", http.StatusBadRequest)
		return
	}

	filepath := filepath.Join(uploadDir, filename)

	// Verify file exists
	if _, err := os.Stat(filepath); os.IsNotExist(err) {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}

	// Detect content type
	data, _ := os.ReadFile(filepath)
	contentType := detectContentType(data)

	w.Header().Set("Content-Type", contentType)
	http.ServeFile(w, r, filepath)
}

// ===== HELPER FUNCTIONS =====

func detectContentType(data []byte) string {
	if len(data) < 4 {
		return "application/octet-stream"
	}

	// JPEG: FF D8 FF
	if data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF {
		return "image/jpeg"
	}

	// PNG: 89 50 4E 47
	if data[0] == 0x89 && data[1] == 0x50 && data[2] == 0x4E && data[3] == 0x47 {
		return "image/png"
	}

	// GIF: 47 49 46 38
	if data[0] == 0x47 && data[1] == 0x49 && data[2] == 0x46 {
		return "image/gif"
	}

	// WebP: RIFF ... WEBP
	if len(data) >= 12 && data[0] == 0x52 && data[1] == 0x49 && data[2] == 0x46 && data[3] == 0x46 &&
		data[8] == 0x57 && data[9] == 0x45 && data[10] == 0x42 && data[11] == 0x50 {
		return "image/webp"
	}

	return "application/octet-stream"
}

func getExtensionFromMIME(contentType string) string {
	mimeMap := map[string]string{
		"image/jpeg":  ".jpg",
		"image/jpg":   ".jpg",
		"image/png":   ".png",
		"image/gif":   ".gif",
		"image/webp":  ".webp",
	}
	if ext, ok := mimeMap[contentType]; ok {
		return ext
	}
	return ".bin"
}

func getAllowedTypes() []string {
	types := []string{}
	for t := range allowedTypes {
		types = append(types, t)
	}
	return types
}

// ===== MIDDLEWARE =====

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Printf("[%s] %s\n", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

// ===== HOME HANDLER =====

func homeHandler(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, UploadResponse{
		Status:  "success",
		Message: "Image Upload API",
		Data: map[string]interface{}{
			"version": "1.0",
			"endpoints": map[string]interface{}{
				"base64_upload": map[string]string{
					"url":    "POST /api/upload/base64",
					"body":   `{"base64": "...", "name": "image"}`,
					"desc":   "Upload image as base64-encoded string",
				},
				"binary_upload": map[string]string{
					"url":    "POST /api/upload/binary?name=image",
					"body":   "raw binary image data",
					"desc":   "Upload raw binary image data",
				},
				"multipart_upload": map[string]string{
					"url":  "POST /api/upload/multipart",
					"body": "multipart/form-data with 'file' field",
					"desc": "Upload via multipart form (HTML forms)",
				},
				"serve_image": map[string]string{
					"url":  "GET /api/uploads/:filename",
					"desc": "Retrieve uploaded image",
				},
			},
			"constraints": map[string]interface{}{
				"max_file_size": fmt.Sprintf("%dMB", maxFileSizeMB),
				"allowed_types": getAllowedTypes(),
			},
		},
	})
}

// ===== MAIN =====

func main() {
	mux := http.NewServeMux()

	// Routes
	mux.HandleFunc("/api", homeHandler)
	mux.HandleFunc("/api/upload/base64", uploadBase64Handler)
	mux.HandleFunc("/api/upload/binary", uploadBinaryHandler)
	mux.HandleFunc("/api/upload/multipart", uploadMultipartHandler)
	mux.HandleFunc("/api/uploads/", serveImageHandler)

	// Middleware
	handler := corsMiddleware(loggingMiddleware(mux))

	// Start server
	port := ":8080"
	fmt.Printf("Starting server on http://localhost%s/api\n", port)
	fmt.Printf("Uploads directory: %s\n", uploadDir)
	fmt.Println("Press Ctrl+C to stop...")

	if err := http.ListenAndServe(port, handler); err != nil {
		log.Fatal("Server error:", err)
	}
}
