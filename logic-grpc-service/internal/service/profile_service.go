package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"logic-grpc-service/internal/db"
	"logic-grpc-service/internal/model"
	"logic-grpc-service/pb"

	"gorm.io/gorm"
)

func profileToProto(p *model.CandidateProfile, hasResume bool) *pb.CandidateProfile {
	return &pb.CandidateProfile{
		ID:             p.ID,
		UserID:         p.UserID,
		Name:           p.Name,
		Phone:          p.Phone,
		Education:      p.Education,
		University:     p.University,
		WorkExperience: p.WorkExperience,
		Skills:         p.Skills,
		HasResume:      hasResume,
	}
}

func hasResume(userID int64) bool {
	var r model.Resume
	return !errors.Is(db.DB.Where("candidate_id = ?", userID).First(&r).Error, gorm.ErrRecordNotFound)
}

func (s *RecruitmentServer) GetProfile(ctx context.Context, req *pb.GetProfileRequest) (*pb.CandidateProfile, error) {
	var profile model.CandidateProfile
	if err := db.DB.Where("user_id = ?", req.UserID).First(&profile).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Return empty profile
			return &pb.CandidateProfile{UserID: req.UserID}, nil
		}
		return nil, fmt.Errorf("查询档案失败: %w", err)
	}
	return profileToProto(&profile, hasResume(req.UserID)), nil
}

func (s *RecruitmentServer) UpdateProfile(ctx context.Context, req *pb.UpdateProfileRequest) (*pb.CandidateProfile, error) {
	var profile model.CandidateProfile
	err := db.DB.Where("user_id = ?", req.UserID).First(&profile).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		profile = model.CandidateProfile{
			UserID:    req.UserID,
			CreatedAt: time.Now(),
		}
	}
	profile.Name = req.Name
	profile.Phone = req.Phone
	profile.Education = req.Education
	profile.University = req.University
	profile.WorkExperience = req.WorkExperience
	profile.Skills = req.Skills
	profile.UpdatedAt = time.Now()

	if profile.ID == 0 {
		if err := db.DB.Create(&profile).Error; err != nil {
			return nil, fmt.Errorf("创建档案失败: %w", err)
		}
	} else {
		if err := db.DB.Save(&profile).Error; err != nil {
			return nil, fmt.Errorf("更新档案失败: %w", err)
		}
	}
	return profileToProto(&profile, hasResume(req.UserID)), nil
}
