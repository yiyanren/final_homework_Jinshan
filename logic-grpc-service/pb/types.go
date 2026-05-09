// Package pb defines all gRPC message types used between web-gin-service and
// logic-grpc-service. Types are plain Go structs with JSON tags; the custom
// JSON codec (codec.go) handles wire encoding so protoc is not required.
package pb

// ─── Common ──────────────────────────────────────────────────────────────────

type CommonResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// ─── Auth ─────────────────────────────────────────────────────────────────────

type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Role     string `json:"role"` // "hr" | "candidate"
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type AuthResponse struct {
	Token    string `json:"token"`
	UserID   int64  `json:"user_id"`
	Role     string `json:"role"`
	Username string `json:"username"`
}

// ─── Job ──────────────────────────────────────────────────────────────────────

type Job struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Requirements string `json:"requirements"`
	SalaryRange string `json:"salary_range"`
	Location    string `json:"location"`
	HrID        int64  `json:"hr_id"`
	HrName      string `json:"hr_name"`
	Status      string `json:"status"` // "active" | "inactive"
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

type CreateJobRequest struct {
	Title        string `json:"title"`
	Description  string `json:"description"`
	Requirements string `json:"requirements"`
	SalaryRange  string `json:"salary_range"`
	Location     string `json:"location"`
	HrID         int64  `json:"hr_id"`
}

type UpdateJobRequest struct {
	JobID        int64  `json:"job_id"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	Requirements string `json:"requirements"`
	SalaryRange  string `json:"salary_range"`
	Location     string `json:"location"`
	HrID         int64  `json:"hr_id"`
}

type TakeDownJobRequest struct {
	JobID int64 `json:"job_id"`
	HrID  int64 `json:"hr_id"`
}

type ListJobsRequest struct {
	Page     int32  `json:"page"`
	PageSize int32  `json:"page_size"`
	Status   string `json:"status"`
}

type ListJobsResponse struct {
	Jobs  []*Job `json:"jobs"`
	Total int64  `json:"total"`
}

type GetJobRequest struct {
	JobID int64 `json:"job_id"`
}

// ─── Candidate Profile ────────────────────────────────────────────────────────

type CandidateProfile struct {
	ID             int64  `json:"id"`
	UserID         int64  `json:"user_id"`
	Name           string `json:"name"`
	Phone          string `json:"phone"`
	Education      string `json:"education"`
	University     string `json:"university"`
	WorkExperience string `json:"work_experience"`
	Skills         string `json:"skills"`
	HasResume      bool   `json:"has_resume"`
}

type GetProfileRequest struct {
	UserID int64 `json:"user_id"`
}

type UpdateProfileRequest struct {
	UserID         int64  `json:"user_id"`
	Name           string `json:"name"`
	Phone          string `json:"phone"`
	Education      string `json:"education"`
	University     string `json:"university"`
	WorkExperience string `json:"work_experience"`
	Skills         string `json:"skills"`
}

// ─── Resume ───────────────────────────────────────────────────────────────────

type UploadResumeRequest struct {
	CandidateID int64  `json:"candidate_id"`
	FileName    string `json:"file_name"`
	FileData    []byte `json:"file_data"`
	ContentType string `json:"content_type"`
}

type UploadResumeResponse struct {
	Success   bool   `json:"success"`
	Message   string `json:"message"`
	ObjectKey string `json:"object_key"`
}

type GetDownloadURLRequest struct {
	CandidateID int64 `json:"candidate_id"`
}

type GetDownloadURLResponse struct {
	DownloadURL string `json:"download_url"`
	FileName    string `json:"file_name"`
	HasResume   bool   `json:"has_resume"`
}

// ─── Application ─────────────────────────────────────────────────────────────

type ApplyRequest struct {
	JobID       int64 `json:"job_id"`
	CandidateID int64 `json:"candidate_id"`
}

type ListApplicationsRequest struct {
	JobID    int64 `json:"job_id"`
	HrID     int64 `json:"hr_id"`
	Page     int32 `json:"page"`
	PageSize int32 `json:"page_size"`
}

type ApplicationRecord struct {
	ID                int64  `json:"id"`
	JobID             int64  `json:"job_id"`
	JobTitle          string `json:"job_title"`
	CandidateID       int64  `json:"candidate_id"`
	CandidateName     string `json:"candidate_name"`
	Phone             string `json:"phone"`
	Education         string `json:"education"`
	University        string `json:"university"`
	WorkExperience    string `json:"work_experience"`
	Skills            string `json:"skills"`
	ResumeDownloadURL string `json:"resume_download_url"`
	AppliedAt         string `json:"applied_at"`
}

type ListApplicationsResponse struct {
	Applications []*ApplicationRecord `json:"applications"`
	Total        int64                `json:"total"`
}

// ─── AI Chat ──────────────────────────────────────────────────────────────────

type ChatRequest struct {
	HrID    int64  `json:"hr_id"`
	Message string `json:"message"`
}

type ChatResponse struct {
	Reply string `json:"reply"`
}

type GetChatHistoryRequest struct {
	HrID int64 `json:"hr_id"`
}

type ConversationMessage struct {
	Role      string `json:"role"` // "user" | "assistant"
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
}

type GetChatHistoryResponse struct {
	Messages []*ConversationMessage `json:"messages"`
}
