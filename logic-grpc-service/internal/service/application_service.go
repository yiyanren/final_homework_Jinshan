package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"logic-grpc-service/internal/db"
	"logic-grpc-service/internal/model"
	ossClient "logic-grpc-service/internal/oss"
	"logic-grpc-service/pb"

	"gorm.io/gorm"
)

func (s *RecruitmentServer) Apply(ctx context.Context, req *pb.ApplyRequest) (*pb.CommonResponse, error) {
	// 1. Verify candidate profile is complete
	var profile model.CandidateProfile
	if err := db.DB.Where("user_id = ?", req.CandidateID).First(&profile).Error; err != nil {
		return nil, fmt.Errorf("请先完善个人档案")
	}
	if profile.Name == "" || profile.Phone == "" || profile.Education == "" {
		return nil, fmt.Errorf("个人档案不完整，请补充姓名、电话、学历后再投递")
	}

	// 2. Verify resume has been uploaded
	var resume model.Resume
	if err := db.DB.Where("candidate_id = ?", req.CandidateID).First(&resume).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("请先上传简历后再投递")
		}
		return nil, fmt.Errorf("查询简历失败: %w", err)
	}

	// 3. Verify job exists and is active
	var job model.Job
	if err := db.DB.First(&job, req.JobID).Error; err != nil {
		return nil, fmt.Errorf("岗位不存在")
	}
	if job.Status != "active" {
		return nil, fmt.Errorf("该岗位已下架，无法投递")
	}

	// 4. Check for duplicate application
	var existing model.Application
	err := db.DB.Where("job_id = ? AND candidate_id = ?", req.JobID, req.CandidateID).First(&existing).Error
	if err == nil {
		return nil, fmt.Errorf("您已经投递过该岗位，请勿重复投递")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("查询投递记录失败: %w", err)
	}

	// 5. Create application
	app := &model.Application{
		JobID:       req.JobID,
		CandidateID: req.CandidateID,
		Status:      "pending",
		AppliedAt:   time.Now(),
	}
	if err := db.DB.Create(app).Error; err != nil {
		return nil, fmt.Errorf("投递失败: %w", err)
	}
	return &pb.CommonResponse{Success: true, Message: "投递成功"}, nil
}

func (s *RecruitmentServer) ListApplications(ctx context.Context, req *pb.ListApplicationsRequest) (*pb.ListApplicationsResponse, error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}

	// Build query: fetch applications for jobs owned by this HR
	query := db.DB.Model(&model.Application{}).
		Joins("JOIN jobs ON jobs.id = applications.job_id").
		Where("jobs.hr_id = ?", req.HrID)
	if req.JobID > 0 {
		query = query.Where("applications.job_id = ?", req.JobID)
	}

	var total int64
	query.Count(&total)

	var apps []model.Application
	if err := query.Order("applications.applied_at DESC").
		Offset(int((page - 1) * pageSize)).
		Limit(int(pageSize)).
		Find(&apps).Error; err != nil {
		return nil, fmt.Errorf("查询投递列表失败: %w", err)
	}

	records := make([]*pb.ApplicationRecord, 0, len(apps))
	for _, app := range apps {
		rec := &pb.ApplicationRecord{
			ID:          app.ID,
			JobID:       app.JobID,
			CandidateID: app.CandidateID,
			AppliedAt:   app.AppliedAt.Format(time.RFC3339),
		}

		// Fetch job title
		var job model.Job
		if err := db.DB.Select("title").First(&job, app.JobID).Error; err == nil {
			rec.JobTitle = job.Title
		}

		// Fetch candidate profile
		var profile model.CandidateProfile
		if err := db.DB.Where("user_id = ?", app.CandidateID).First(&profile).Error; err == nil {
			rec.CandidateName = profile.Name
			rec.Phone = profile.Phone
			rec.Education = profile.Education
			rec.University = profile.University
			rec.WorkExperience = profile.WorkExperience
			rec.Skills = profile.Skills
		}

		// Fetch resume download URL
		var resume model.Resume
		if err := db.DB.Where("candidate_id = ?", app.CandidateID).First(&resume).Error; err == nil {
			if url, err := ossClient.GetDownloadURL(resume.ObjectKey); err == nil {
				rec.ResumeDownloadURL = url
			}
		}

		records = append(records, rec)
	}

	return &pb.ListApplicationsResponse{Applications: records, Total: total}, nil
}
