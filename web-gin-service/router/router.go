package router

import (
	"web-gin-service/handler"
	"web-gin-service/middleware"

	"github.com/gin-gonic/gin"
)

func Setup(r *gin.Engine) {
	r.Use(middleware.CORS())

	api := r.Group("/api")

	// ── Public: Auth ─────────────────────────────────────────────────────────
	auth := api.Group("/auth")
	{
		auth.POST("/register", handler.Register)
		auth.POST("/login", handler.Login)
	}

	// ── Public: Job browsing ──────────────────────────────────────────────────
	api.GET("/jobs", handler.ListJobs)
	api.GET("/jobs/:id", handler.GetJob)

	// ── Candidate-only routes ─────────────────────────────────────────────────
	candidate := api.Group("/candidate",
		middleware.Auth(),
		middleware.RequireRole("candidate"),
	)
	{
		candidate.GET("/profile", handler.GetProfile)
		candidate.PUT("/profile", handler.UpdateProfile)
		candidate.POST("/resume", handler.UploadResume)
		candidate.GET("/resume/url", handler.GetResumeDownloadURL)
		candidate.POST("/apply", handler.Apply)
	}

	// ── HR-only routes ────────────────────────────────────────────────────────
	hr := api.Group("/hr",
		middleware.Auth(),
		middleware.RequireRole("hr"),
	)
	{
		hr.POST("/jobs", handler.CreateJob)
		hr.PUT("/jobs/:id", handler.UpdateJob)
		hr.PATCH("/jobs/:id/takedown", handler.TakeDownJob)

		hr.GET("/applications", handler.ListApplications)
		hr.GET("/candidates/:id/resume", handler.GetCandidateResumeURL)

		hr.POST("/ai/chat", handler.Chat)
		hr.GET("/ai/history", handler.GetChatHistory)
	}
}
