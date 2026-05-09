package model

import "time"

// User stores both HR and candidate accounts.
type User struct {
	ID           int64     `gorm:"primaryKey;autoIncrement"`
	Username     string    `gorm:"uniqueIndex;size:64;not null"`
	PasswordHash string    `gorm:"size:128;not null"`
	Role         string    `gorm:"size:16;not null"` // "hr" | "candidate"
	CreatedAt    time.Time
}

// Job represents a job posting created by an HR user.
type Job struct {
	ID           int64     `gorm:"primaryKey;autoIncrement"`
	Title        string    `gorm:"size:128;not null"`
	Description  string    `gorm:"type:text"`
	Requirements string    `gorm:"type:text"`
	SalaryRange  string    `gorm:"size:64"`
	Location     string    `gorm:"size:64"`
	HrID         int64     `gorm:"not null;index"`
	Status       string    `gorm:"size:16;default:'active'"` // "active" | "inactive"
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// CandidateProfile holds a candidate's structured personal information.
type CandidateProfile struct {
	ID             int64     `gorm:"primaryKey;autoIncrement"`
	UserID         int64     `gorm:"uniqueIndex;not null"`
	Name           string    `gorm:"size:64"`
	Phone          string    `gorm:"size:32"`
	Education      string    `gorm:"size:32"`
	University     string    `gorm:"size:128"`
	WorkExperience string    `gorm:"type:text"`
	Skills         string    `gorm:"type:text"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// Resume stores the OSS object metadata for a candidate's uploaded resume.
type Resume struct {
	ID          int64     `gorm:"primaryKey;autoIncrement"`
	CandidateID int64     `gorm:"uniqueIndex;not null"` // one resume per candidate
	ObjectKey   string    `gorm:"size:256;not null"`
	FileName    string    `gorm:"size:256"`
	FileSize    int64
	UploadedAt  time.Time
}

// Application records a candidate applying for a job.
type Application struct {
	ID          int64     `gorm:"primaryKey;autoIncrement"`
	JobID       int64     `gorm:"not null;uniqueIndex:idx_job_candidate"`
	CandidateID int64     `gorm:"not null;uniqueIndex:idx_job_candidate"`
	Status      string    `gorm:"size:32;default:'pending'"`
	AppliedAt   time.Time
}

// AIConversation stores each message in an HR's AI chat history.
type AIConversation struct {
	ID        int64     `gorm:"primaryKey;autoIncrement"`
	HrID      int64     `gorm:"not null;index"`
	Role      string    `gorm:"size:16;not null"` // "user" | "assistant"
	Content   string    `gorm:"type:text;not null"`
	CreatedAt time.Time
}
