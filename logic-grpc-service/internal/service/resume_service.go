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

func (s *RecruitmentServer) UploadResume(ctx context.Context, req *pb.UploadResumeRequest) (*pb.UploadResumeResponse, error) {
	if len(req.FileData) == 0 {
		return nil, fmt.Errorf("文件内容为空")
	}

	// Validate file type (extension + magic number)
	if err := ossClient.ValidateFileType(req.FileName, req.FileData); err != nil {
		return &pb.UploadResumeResponse{Success: false, Message: err.Error()}, nil
	}

	objectKey := ossClient.ObjectKey(req.CandidateID, req.FileName)
	if err := ossClient.Upload(objectKey, req.FileData, req.ContentType); err != nil {
		return nil, fmt.Errorf("OSS 上传失败: %w", err)
	}

	// Upsert resume metadata (one resume per candidate)
	var resume model.Resume
	err := db.DB.Where("candidate_id = ?", req.CandidateID).First(&resume).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		resume = model.Resume{CandidateID: req.CandidateID}
	}
	resume.ObjectKey = objectKey
	resume.FileName = req.FileName
	resume.FileSize = int64(len(req.FileData))
	resume.UploadedAt = time.Now()

	if resume.ID == 0 {
		err = db.DB.Create(&resume).Error
	} else {
		err = db.DB.Save(&resume).Error
	}
	if err != nil {
		return nil, fmt.Errorf("保存简历元数据失败: %w", err)
	}

	return &pb.UploadResumeResponse{
		Success:   true,
		Message:   "简历上传成功",
		ObjectKey: objectKey,
	}, nil
}

func (s *RecruitmentServer) GetDownloadURL(ctx context.Context, req *pb.GetDownloadURLRequest) (*pb.GetDownloadURLResponse, error) {
	var resume model.Resume
	if err := db.DB.Where("candidate_id = ?", req.CandidateID).First(&resume).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &pb.GetDownloadURLResponse{HasResume: false}, nil
		}
		return nil, fmt.Errorf("查询简历失败: %w", err)
	}

	signedURL, err := ossClient.GetDownloadURL(resume.ObjectKey)
	if err != nil {
		return nil, fmt.Errorf("生成下载链接失败: %w", err)
	}

	return &pb.GetDownloadURLResponse{
		DownloadURL: signedURL,
		FileName:    resume.FileName,
		HasResume:   true,
	}, nil
}
