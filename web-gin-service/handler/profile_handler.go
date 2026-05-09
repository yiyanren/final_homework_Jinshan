package handler

import (
	"net/http"

	"web-gin-service/pb"

	"github.com/gin-gonic/gin"
)

// GetProfile godoc
// GET /api/candidate/profile
func GetProfile(c *gin.Context) {
	userID := mustUserID(c)
	resp, err := GrpcClient.GetProfile(c.Request.Context(), &pb.GetProfileRequest{UserID: userID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// UpdateProfile godoc
// PUT /api/candidate/profile
func UpdateProfile(c *gin.Context) {
	userID := mustUserID(c)
	var body struct {
		Name           string `json:"name"`
		Phone          string `json:"phone"`
		Education      string `json:"education"`
		University     string `json:"university"`
		WorkExperience string `json:"work_experience"`
		Skills         string `json:"skills"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	resp, err := GrpcClient.UpdateProfile(c.Request.Context(), &pb.UpdateProfileRequest{
		UserID:         userID,
		Name:           body.Name,
		Phone:          body.Phone,
		Education:      body.Education,
		University:     body.University,
		WorkExperience: body.WorkExperience,
		Skills:         body.Skills,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}
