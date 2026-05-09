package handler

import (
	"io"
	"net/http"

	"web-gin-service/pb"

	"github.com/gin-gonic/gin"
)

const maxResumeSize = 20 << 20 // 20 MB

// UploadResume godoc
// POST /api/candidate/resume   multipart/form-data  field: "file"
func UploadResume(c *gin.Context) {
	userID := mustUserID(c)

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择要上传的文件"})
		return
	}
	defer file.Close()

	if header.Size > maxResumeSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": "文件大小超过 20MB 限制"})
		return
	}

	data, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取文件失败"})
		return
	}

	contentType := header.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	resp, err := GrpcClient.UploadResume(c.Request.Context(), &pb.UploadResumeRequest{
		CandidateID: userID,
		FileName:    header.Filename,
		FileData:    data,
		ContentType: contentType,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if !resp.Success {
		c.JSON(http.StatusBadRequest, gin.H{"error": resp.Message})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": resp.Message})
}

// GetResumeDownloadURL godoc
// GET /api/candidate/resume/url
func GetResumeDownloadURL(c *gin.Context) {
	userID := mustUserID(c)
	resp, err := GrpcClient.GetDownloadURL(c.Request.Context(), &pb.GetDownloadURLRequest{CandidateID: userID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// GetCandidateResumeURL for HR to download a specific candidate's resume
// GET /api/hr/candidates/:id/resume
func GetCandidateResumeURL(c *gin.Context) {
	var req struct {
		CandidateID int64 `uri:"id"`
	}
	if err := c.ShouldBindUri(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的候选人 ID"})
		return
	}
	resp, err := GrpcClient.GetDownloadURL(c.Request.Context(), &pb.GetDownloadURLRequest{CandidateID: req.CandidateID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}
