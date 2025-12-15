package main

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

/* ================= CONFIG ================= */

type Config struct {
	StorageType string
	LocalPath   string
	S3Endpoint  string
	S3AccessKey string
	S3SecretKey string
	S3Bucket    string
	S3Region    string
	UseSSL      bool
	DBUri       string
}

var config = Config{
	StorageType: getEnv("STORAGE_TYPE", "local"),
	LocalPath:   getEnv("LOCAL_PATH", "./uploads"),
	S3Endpoint:  getEnv("S3_ENDPOINT", "localhost:9000"),
	S3AccessKey: os.Getenv("S3_ACCESS_KEY"),
	S3SecretKey: os.Getenv("S3_SECRET_KEY"),
	S3Bucket:    getEnv("S3_BUCKET", "uploads"),
	S3Region:    getEnv("S3_REGION", "us-east-1"),
	DBUri:       getEnv("MONGO_URI", "mongodb://localhost:27017"),
	UseSSL:      false,
}

func getEnv(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

/* ================= GLOBAL ================= */

var (
	mongoClient     *mongo.Client
	imageCollection *mongo.Collection
	s3Client        *minio.Client
)

/* ================= MODELS ================= */

type ImageRecord struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Filename    string             `json:"filename"`
	ContentType string             `json:"content_type"`
	Size        int64              `json:"size"`
	ETag        string             `json:"etag"`
	MD5         string             `json:"md5"`
	Bucket      string             `json:"bucket"`
	Key         string             `json:"key"`
	StorageType string             `json:"storage_type"`
	LocalPath   string             `json:"local_path,omitempty"`
	UploadedAt  time.Time          `json:"uploaded_at"`
}

/* ================= HELPERS ================= */

func md5sum(data []byte) string {
	h := md5.Sum(data)
	return fmt.Sprintf("%x", h)
}

func generateKey(filename string) string {
	return fmt.Sprintf("images/%d_%s", time.Now().UnixMilli(), filename)
}

func respond(w http.ResponseWriter, code int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(payload)
}

/* ================= STORAGE ================= */

func storeLocal(key string, data []byte) (string, error) {
	full := filepath.Join(config.LocalPath, key)
	if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
		return "", err
	}
	return full, os.WriteFile(full, data, 0644)
}

func storeS3(ctx context.Context, key string, data []byte, ct string) (string, error) {
	info, err := s3Client.PutObject(ctx, config.S3Bucket, key,
		bytes.NewReader(data), int64(len(data)),
		minio.PutObjectOptions{ContentType: ct},
	)
	if err != nil {
		return "", err
	}
	return info.ETag, nil
}

/* ================= DB ================= */

func initMongo() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	c, err := mongo.Connect(ctx, options.Client().ApplyURI(config.DBUri))
	if err != nil {
		log.Fatal(err)
	}
	mongoClient = c
	imageCollection = c.Database("tutorial_db").Collection("images")
}

/* ================= HANDLER ================= */

func uploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respond(w, 405, "method not allowed")
		return
	}

	file, h, err := r.FormFile("file")
	if err != nil {
		respond(w, 400, "file required")
		return
	}
	defer file.Close()

	data, _ := io.ReadAll(file)
	key := generateKey(h.Filename)
	md5 := md5sum(data)

	ctx := context.Background()
	var etag string

	if config.StorageType == "s3" {
		etag, err = storeS3(ctx, key, data, h.Header.Get("Content-Type"))
	} else {
		_, err = storeLocal(key, data)
		etag = md5
	}
	if err != nil {
		respond(w, 500, err.Error())
		return
	}

	record := ImageRecord{
		ID:          primitive.NewObjectID(),
		Filename:    h.Filename,
		ContentType: h.Header.Get("Content-Type"),
		Size:        int64(len(data)),
		ETag:        etag,
		MD5:         md5,
		Bucket:      config.S3Bucket,
		Key:         key,
		StorageType: config.StorageType,
		UploadedAt:  time.Now(),
	}

	imageCollection.InsertOne(ctx, record)
	respond(w, 201, record)
}

/* ================= MAIN ================= */

func main() {
	initMongo()

	if config.StorageType == "s3" {
		c, err := minio.New(config.S3Endpoint, &minio.Options{
			Creds:  credentials.NewStaticV4(config.S3AccessKey, config.S3SecretKey, ""),
			Secure: config.UseSSL,
		})
		if err != nil {
			log.Fatal(err)
		}
		s3Client = c
	}

	http.HandleFunc("/api/upload", uploadHandler)

	fmt.Println("Server running :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
