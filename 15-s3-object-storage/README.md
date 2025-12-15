# Tutorial 15: S3-Compatible Object Storage (MinIO/AWS S3)

## Overview
Build an image storage system supporting S3-compatible storage (MinIO or AWS S3) with MongoDB metadata. Demonstrates switching between local and S3 storage, S3 metadata handling, ETags, and production-oriented architecture.

## Architecture

### Storage Options

1. **Local Storage**: Files stored in `./uploads/` directory
2. **S3/MinIO Storage**: Files stored in S3-compatible object storage

### Data Flow
```
Upload → Detect Type → Validate
    ↓
Local Storage          S3 Storage
    ↓                      ↓
Save File          Upload to Bucket
    ↓                      ↓
Local Path         S3 Key + ETag
    ↓                      ↓
MongoDB Metadata Record
    ↓
Response with URLs
```

## S3 Metadata

### ObjectInfo (Retrieved from S3)
```go
type S3Metadata struct {
    VersionID    string            // S3 version ID
    StorageClass string            // STANDARD, GLACIER, etc.
    LastModified time.Time         // Last modified timestamp
    Metadata     map[string]string // Custom user metadata
}
```

### ETag (Entity Tag)
- Unique identifier for object version
- Format: `"hash"` for single upload, `"hash-n"` for multipart
- Used for cache validation and version control

```go
// Example ETag: "5d41402abc4b2a76b9719d911017c592"
if response.Header.Get("ETag") == cachedETag {
    // Object hasn't changed
}
```

### MongoDB Record
```go
type ImageRecord struct {
    ID          primitive.ObjectID
    Filename    string
    ContentType string
    Size        int64
    ETag        string
    MD5         string
    Bucket      string           // S3 bucket or "local"
    Key         string           // S3 key or file path
    StorageType string           // "s3" or "local"
    LocalPath   string           // Only for local storage
    S3Metadata  S3Metadata       // Only for S3
    UploadedAt  time.Time
    UpdatedAt   time.Time
}
```

## MinIO Setup

### Docker Container
```bash
docker run -d \
  -p 9000:9000 \
  -p 9001:9001 \
  -e MINIO_ROOT_USER=minioadmin \
  -e MINIO_ROOT_PASSWORD=minioadmin \
  minio/minio server /data --console-address ":9001"
```

**Access**:
- S3 API: `localhost:9000`
- Console: `http://localhost:9001` (user: minioadmin, pass: minioadmin)

### AWS S3
Replace MinIO settings with AWS credentials:

```bash
export S3_ENDPOINT=s3.amazonaws.com
export S3_ACCESS_KEY=your_access_key
export S3_SECRET_KEY=your_secret_key
export S3_BUCKET=your-bucket
export S3_REGION=us-east-1
export STORAGE_TYPE=s3
```

## Configuration

### Environment Variables
```bash
# Storage type: "local" or "s3"
export STORAGE_TYPE=local

# For S3/MinIO
export S3_ENDPOINT=localhost:9000
export S3_ACCESS_KEY=minioadmin
export S3_SECRET_KEY=minioadmin
export S3_BUCKET=uploads
export S3_REGION=us-east-1

# Database
export MONGO_URI=mongodb://localhost:27017
```

### Config Struct
```go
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
```

## File Upload to S3

### Using MinIO Go Client

```go
import "github.com/minio/minio-go/v7"

// Initialize client
client, err := minio.New(endpoint, &minio.Options{
    Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
    Secure: useSSL,
})

// Upload object
info, err := client.PutObject(
    ctx,
    bucketName,
    objectKey,
    bytes.NewReader(data),
    int64(len(data)),
    minio.PutObjectOptions{
        ContentType: "image/jpeg",
        UserMetadata: map[string]string{
            "md5": md5Hash,
        },
    },
)

// info.ETag contains the entity tag
```

### File Key Structure
```
images/1702556400000_profile.jpg
       └── timestamp + filename
```

## Storage Switching

### Unified Interface
```go
// Storage abstraction
if config.StorageType == "s3" {
    etag, metadata, err := storeS3(ctx, key, data, contentType)
} else {
    localPath, err := storeLocal(key, data)
}

// Single metadata format
record := ImageRecord{
    StorageType: config.StorageType,
    Bucket:      bucket,
    Key:         key,
    S3Metadata:  s3Meta,
    LocalPath:   localPath,
}
```

### Benefits
- Switch storage without code changes
- Environment-based configuration
- Unified API for both backends

## API Responses

### Upload Success
```json
{
  "status": "success",
  "message": "Image uploaded successfully",
  "data": {
    "filename": "photo.jpg",
    "content_type": "image/jpeg",
    "size": 245632,
    "etag": "5d41402abc4b2a76b9719d911017c592",
    "md5": "5d41402abc4b2a76b9719d911017c592",
    "bucket": "uploads",
    "key": "images/1702556400000_photo.jpg",
    "storage_type": "s3",
    "url": "s3://uploads/images/1702556400000_photo.jpg",
    "s3_metadata": {
      "version_id": "null",
      "storage_class": "STANDARD",
      "last_modified": "2025-12-14T10:30:00Z",
      "metadata": {
        "md5": "5d41402abc4b2a76b9719d911017c592"
      }
    },
    "uploaded_at": "2025-12-14T10:30:00Z"
  }
}
```

### List Images
```json
{
  "status": "success",
  "message": "Images retrieved successfully",
  "data": [
    {
      "id": "507f1f77bcf86cd799439011",
      "filename": "photo.jpg",
      "content_type": "image/jpeg",
      "size": 245632,
      "etag": "5d41402abc4b2a76b9719d911017c592",
      "storage_type": "s3",
      "key": "images/1702556400000_photo.jpg",
      "uploaded_at": "2025-12-14T10:30:00Z"
    }
  ]
}
```

## CURL Examples

### Setup Environment
```bash
export STORAGE_TYPE=local
export MONGO_URI=mongodb://localhost:27017

# For S3:
# export STORAGE_TYPE=s3
# export S3_ENDPOINT=localhost:9000
# export S3_ACCESS_KEY=minioadmin
# export S3_SECRET_KEY=minioadmin
```

### Upload Image
```bash
curl -X POST http://localhost:8080/api/upload \
  -F "file=@/path/to/image.jpg"

# Response includes S3 metadata and ETag
```

### List All Images
```bash
curl http://localhost:8080/api/images

# Returns all image records with metadata
```

### Get Image
```bash
curl http://localhost:8080/api/images/507f1f77bcf86cd799439011 \
  -o downloaded_image.jpg

# Returns binary image data with Content-Type header
```

### Delete Image
```bash
curl -X DELETE http://localhost:8080/api/images/507f1f77bcf86cd799439011

# Deletes from both storage (S3/local) and MongoDB
```

## Installation

### Dependencies
```bash
go mod init tutorial-15
go get github.com/minio/minio-go/v7
go get go.mongodb.org/mongo-driver
```

### Start Services

**MongoDB**:
```bash
docker run -d -p 27017:27017 --name mongodb mongo:latest
```

**MinIO** (optional):
```bash
docker run -d \
  -p 9000:9000 \
  -p 9001:9001 \
  -e MINIO_ROOT_USER=minioadmin \
  -e MINIO_ROOT_PASSWORD=minioadmin \
  minio/minio server /data --console-address ":9001"
```

### Run Server
```bash
export STORAGE_TYPE=local
go run main.go

# Or with S3:
export STORAGE_TYPE=s3
export S3_ENDPOINT=localhost:9000
export S3_ACCESS_KEY=minioadmin
export S3_SECRET_KEY=minioadmin
go run main.go
```

## Key Concepts

### ETag vs MD5
- **ETag**: S3-assigned identifier, may not be MD5 for multipart uploads
- **MD5**: Always calculated from file content, for verification

### Content-Type Detection
```go
// Detect from file headers, not extension
contentType := detectContentType(imageData)
```

### Context & Timeouts
```go
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()

s3Client.PutObject(ctx, ...)
```

### Object Lifecycle
```
Create → Upload → Store Metadata → Retrieve → Delete
          (S3/Local)  (MongoDB)    (Get ID)   (Cleanup)
```

## Best Practices

1. **Always detect MIME type from file content** - Don't trust extensions
2. **Calculate MD5 for verification** - Even if using ETags
3. **Generate unique keys with timestamps** - Prevent collisions
4. **Store metadata separately** - Makes queries efficient
5. **Support both local and S3** - Environment-based configuration
6. **Handle S3 errors gracefully** - Network timeouts, auth failures
7. **Delete from both storage and database** - Consistent state
8. **Use contexts with timeouts** - Prevent hanging requests

## Summary

This tutorial demonstrates:
- ✓ S3-compatible storage (MinIO/AWS S3)
- ✓ Metadata storage in MongoDB
- ✓ ETag and version management
- ✓ Switching between local and S3 storage
- ✓ Unified API for both backends
- ✓ Production-ready error handling
- ✓ CRUD operations with storage abstraction
- ✓ S3 object lifecycle management
