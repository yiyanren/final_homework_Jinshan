package handler

import (
	"net/http"
	"strconv"

	"web-gin-service/pb"

	"github.com/gin-gonic/gin"
)

// ListJobs godoc
// GET /api/jobs?page=1&page_size=10&status=active
// Public: no auth required.
func ListJobs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	status := c.Query("status")

	resp, err := GrpcClient.ListJobs(c.Request.Context(), &pb.ListJobsRequest{
		Page:     int32(page),
		PageSize: int32(pageSize),
		Status:   status,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// GetJob godoc
// GET /api/jobs/:id
func GetJob(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的岗位 ID"})
		return
	}
	resp, err := GrpcClient.GetJob(c.Request.Context(), &pb.GetJobRequest{JobID: id})
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// CreateJob godoc
// POST /api/hr/jobs   (requires HR auth)
func CreateJob(c *gin.Context) {
	hrID := mustUserID(c)
	var body struct {
		Title        string `json:"title"`
		Description  string `json:"description"`
		Requirements string `json:"requirements"`
		SalaryRange  string `json:"salary_range"`
		Location     string `json:"location"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	resp, err := GrpcClient.CreateJob(c.Request.Context(), &pb.CreateJobRequest{
		Title:        body.Title,
		Description:  body.Description,
		Requirements: body.Requirements,
		SalaryRange:  body.SalaryRange,
		Location:     body.Location,
		HrID:         hrID,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// UpdateJob godoc
// PUT /api/hr/jobs/:id
func UpdateJob(c *gin.Context) {
	hrID := mustUserID(c)
	jobID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的岗位 ID"})
		return
	}
	var body struct {
		Title        string `json:"title"`
		Description  string `json:"description"`
		Requirements string `json:"requirements"`
		SalaryRange  string `json:"salary_range"`
		Location     string `json:"location"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	resp, err := GrpcClient.UpdateJob(c.Request.Context(), &pb.UpdateJobRequest{
		JobID:        jobID,
		Title:        body.Title,
		Description:  body.Description,
		Requirements: body.Requirements,
		SalaryRange:  body.SalaryRange,
		Location:     body.Location,
		HrID:         hrID,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// TakeDownJob godoc
// PATCH /api/hr/jobs/:id/takedown
func TakeDownJob(c *gin.Context) {
	hrID := mustUserID(c)
	jobID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的岗位 ID"})
		return
	}
	resp, err := GrpcClient.TakeDownJob(c.Request.Context(), &pb.TakeDownJobRequest{
		JobID: jobID,
		HrID:  hrID,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func mustUserID(c *gin.Context) int64 {
	v, _ := c.Get("user_id")
	id, _ := v.(int64)
	return id
}
