# Tutorial 14: Image Upload APIs

## Overview
Build multiple image upload APIs supporting base64, raw binary, and multipart/form-data. Includes validation, local file storage, MIME type detection, and structured JSON responses.

## Features

- **Base64 Upload**: Upload images as base64-encoded strings in JSON
- **Binary Upload**: Upload raw binary image data
- **Multipart Upload**: Upload via HTML forms (multipart/form-data)
- **MIME Detection**: Automatically detect image type from file headers
- **File Validation**: Size limits and format validation
- **Secure Storage**: Prevent directory traversal attacks
- **Image Serving**: Retrieve uploaded images by filename

## Upload Methods

### 1. Base64 Upload

Send image as base64-encoded JSON:

```go
type UploadRequest struct {
    Base64 string `json:"base64"`
    Name   string `json:"name"`
}
```

**curl example**:
```bash
# Convert image to base64
base64_data=$(base64 < image.jpg)

curl -X POST http://localhost:8080/api/upload/base64 \
  -H "Content-Type: application/json" \
  -d "{
    \"base64\": \"$base64_data\",
    \"name\": \"my-photo\"
  }"
```

**Advantages**:
- Easy to send over JSON APIs
- Works in all browsers
- No streaming required

**Disadvantages**:
- 33% size increase (base64 encoding)
- Slower for large files

### 2. Binary Upload

Send raw binary data:

```bash
curl -X POST "http://localhost:8080/api/upload/binary?name=my-photo" \
  --data-binary @image.jpg
```

**Advantages**:
- Minimal overhead
- Fast for large files
- Direct file transfer

**Disadvantages**:
- Requires special handling
- Not ideal for form submissions

### 3. Multipart Form-Data

Upload via HTML forms:

```html
<form action="http://localhost:8080/api/upload/multipart" method="POST" enctype="multipart/form-data">
  <input type="file" name="file" accept="image/*">
  <button type="submit">Upload</button>
</form>
```

**curl example**:
```bash
curl -X POST http://localhost:8080/api/upload/multipart \
  -F "file=@image.jpg"
```

**Advantages**:
- Standard HTML form submission
- Works with browsers
- Can upload multiple files with metadata

## MIME Type Detection

### Magic Bytes (File Signatures)

```go
func detectContentType(data []byte) string {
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
}
```

**Why magic bytes?**
- Can't trust file extensions (`.jpg` could contain PNG)
- Prevents uploading malicious files disguised as images
- Standard approach in file validation

### Supported Formats
- JPEG (`.jpg`, `.jpeg`)
- PNG (`.png`)
- GIF (`.gif`)
- WebP (`.webp`)

## File Storage

### Directory Structure
```
./uploads/
  ├── 1702556400000_my-photo.jpg
  ├── 1702556401500_profile.png
  └── 1702556403000_banner.webp
```

**Filename Strategy**:
- Timestamp + original name
- Prevents collisions
- Preserves original name for reference

### Security Measures

1. **Directory Traversal Prevention**:
```go
if strings.Contains(filename, "..") || strings.Contains(filename, "/") {
    http.Error(w, "Invalid filename", http.StatusBadRequest)
    return
}
```

2. **File Size Limits**:
```go
const maxFileSize = 50 * 1024 * 1024  // 50MB

if int64(len(imageData)) > maxFileSize {
    respondJSON(w, http.StatusBadRequest, ...)
    return
}
```

3. **Content Type Validation**:
- Only allow image/* types
- Check magic bytes, not extension

## Response Format

### Success Response
```json
{
  "status": "success",
  "message": "Image uploaded successfully (base64)",
  "data": {
    "filename": "1702556400000_my-photo.jpg",
    "content_type": "image/jpeg",
    "size": 245632,
    "path": "./uploads/1702556400000_my-photo.jpg",
    "url": "/api/uploads/1702556400000_my-photo.jpg",
    "uploaded_at": "2025-12-14T10:30:00Z"
  }
}
```

### Error Response
```json
{
  "status": "error",
  "message": "",
  "error": "File size exceeds maximum of 50MB"
}
```

## Running the Server

```bash
go run main.go
```

Output:
```
Starting server on http://localhost:8080/api
Uploads directory: ./uploads
```

## CURL Examples

### Upload Base64
```bash
curl -X POST http://localhost:8080/api/upload/base64 \
  -H "Content-Type: application/json" \
  -d '{
    "base64": "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==",
    "name": "test-image"
  }'
```

### Upload Binary
```bash
curl -X POST "http://localhost:8080/api/upload/binary?name=photo" \
  -H "Content-Type: application/octet-stream" \
  --data-binary @/path/to/image.jpg
```

### Upload Multipart
```bash
curl -X POST http://localhost:8080/api/upload/multipart \
  -F "file=@/path/to/image.jpg"
```

### Retrieve Image
```bash
curl http://localhost:8080/api/uploads/1702556400000_my-photo.jpg \
  -o downloaded_image.jpg
```

## Base64 Encoding Examples

### macOS/Linux
```bash
# Encode file to base64
base64 -i image.jpg

# Encode and copy to clipboard
base64 -i image.jpg | pbcopy

# Decode base64 to file
echo "iVBORw0KGgo..." | base64 -d > image.jpg
```

### Node.js
```bash
node -e "console.log(require('fs').readFileSync('image.jpg').toString('base64'))"
```

### Python
```bash
python3 -c "import base64; print(base64.b64encode(open('image.jpg', 'rb').read()).decode())"
```

## Best Practices

1. **Validate file size first** - Before decoding/processing
2. **Use magic bytes for MIME detection** - Don't trust extensions
3. **Sanitize filenames** - Remove/replace special characters
4. **Implement rate limiting** - Prevent abuse
5. **Use unique filenames** - Timestamp + ID prevents collisions
6. **Log uploads** - Track who uploads what
7. **Store metadata separately** - For future database integration
8. **Delete unused uploads** - Implement cleanup routines

## Summary

This tutorial demonstrates:
- ✓ Multiple upload methods (base64, binary, multipart)
- ✓ MIME type detection from file magic bytes
- ✓ File validation and size limits
- ✓ Secure filename generation
- ✓ Directory traversal prevention
- ✓ Structured error/success responses
- ✓ Image serving from local storage
- ✓ Production-ready error handling
