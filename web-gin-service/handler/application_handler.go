package handler

import (
	"net/http"
	"strconv"

	"web-gin-service/pb"

	"github.com/gin-gonic/gin"
)

// Apply godoc
// POST /api/candidate/apply
func Apply(c *gin.Context) {
	candidateID := mustUserID(c)
	var body struct {
		JobID int64 `json:"job_id"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.JobID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供有效的 job_id"})
		return
	}
	resp, err := GrpcClient.Apply(c.Request.Context(), &pb.ApplyRequest{
		JobID:       body.JobID,
		CandidateID: candidateID,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// ListApplications godoc
// GET /api/hr/applications?job_id=&page=1&page_size=10
func ListApplications(c *gin.Context) {
	hrID := mustUserID(c)
	jobID, _ := strconv.ParseInt(c.Query("job_id"), 10, 64)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	resp, err := GrpcClient.ListApplications(c.Request.Context(), &pb.ListApplicationsRequest{
		HrID:     hrID,
		JobID:    jobID,
		Page:     int32(page),
		PageSize: int32(pageSize),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}
