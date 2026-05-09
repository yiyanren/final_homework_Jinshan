package oss

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

var (
	client     *oss.Client
	bucket     *oss.Bucket
	bucketName string
	expireSeconds int64
)

// Init initialises the OSS client.
func Init(endpoint, accessKeyID, accessKeySecret, bktName string, expire int64) error {
	c, err := oss.New(endpoint, accessKeyID, accessKeySecret)
	if err != nil {
		return fmt.Errorf("oss.New: %w", err)
	}
	b, err := c.Bucket(bktName)
	if err != nil {
		return fmt.Errorf("oss.Bucket: %w", err)
	}
	client = c
	bucket = b
	bucketName = bktName
	expireSeconds = expire
	return nil
}

// allowedMagic maps allowed MIME prefix/magic bytes to true.
// We check the first 8 bytes (magic number) of the uploaded file.
var allowedMagic = map[string]bool{
	"pdf": true,
	"doc": true,
}

// ValidateFileType checks extension and file header (magic number).
// Allowed: PDF, DOC, DOCX.
func ValidateFileType(fileName string, data []byte) error {
	// Extension check
	ext := ""
	for i := len(fileName) - 1; i >= 0; i-- {
		if fileName[i] == '.' {
			ext = fileName[i+1:]
			break
		}
	}
	switch ext {
	case "pdf", "PDF", "doc", "DOC", "docx", "DOCX":
	default:
		return fmt.Errorf("不支持的文件格式 .%s，仅允许 PDF/DOC/DOCX", ext)
	}

	// Magic number check (file header)
	if len(data) < 4 {
		return fmt.Errorf("文件内容为空或过小")
	}
	detected := http.DetectContentType(data)
	switch ext {
	case "pdf", "PDF":
		if detected != "application/pdf" && !(len(data) >= 4 && string(data[:4]) == "%PDF") {
			return fmt.Errorf("文件头校验失败：文件内容与 PDF 格式不符")
		}
	case "doc", "DOC":
		// DOC: D0 CF 11 E0
		if len(data) < 4 || data[0] != 0xD0 || data[1] != 0xCF || data[2] != 0x11 || data[3] != 0xE0 {
			return fmt.Errorf("文件头校验失败：文件内容与 DOC 格式不符")
		}
	case "docx", "DOCX":
		// DOCX is a ZIP: PK (50 4B 03 04)
		if len(data) < 4 || data[0] != 0x50 || data[1] != 0x4B || data[2] != 0x03 || data[3] != 0x04 {
			return fmt.Errorf("文件头校验失败：文件内容与 DOCX 格式不符")
		}
	}
	_ = allowedMagic
	return nil
}

// Upload streams file bytes to the private OSS bucket.
// Returns the object key on success.
func Upload(objectKey string, data []byte, contentType string) error {
	reader := bytes.NewReader(data)
	opts := []oss.Option{
		oss.ContentType(contentType),
		oss.ContentLength(int64(len(data))),
	}
	return bucket.PutObject(objectKey, reader, opts...)
}

// GetDownloadURL generates a time-limited presigned download URL.
func GetDownloadURL(objectKey string) (string, error) {
	signedURL, err := bucket.SignURL(objectKey, oss.HTTPGet, expireSeconds)
	if err != nil {
		return "", fmt.Errorf("SignURL: %w", err)
	}
	return signedURL, nil
}

// ObjectKey builds a canonical OSS key for a candidate's resume.
func ObjectKey(candidateID int64, fileName string) string {
	return fmt.Sprintf("resumes/%d/%d_%s", candidateID, time.Now().Unix(), fileName)
}

// GetObject downloads an object from OSS (used for server-side processing if needed).
func GetObject(objectKey string) ([]byte, error) {
	body, err := bucket.GetObject(objectKey)
	if err != nil {
		return nil, err
	}
	defer body.Close()
	return io.ReadAll(body)
}
