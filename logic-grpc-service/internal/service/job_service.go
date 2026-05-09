package service

import (
	"context"
	"fmt"
	"time"

	"logic-grpc-service/internal/db"
	"logic-grpc-service/internal/model"
	"logic-grpc-service/pb"
)

func jobToProto(j *model.Job, hrName string) *pb.Job {
	return &pb.Job{
		ID:           j.ID,
		Title:        j.Title,
		Description:  j.Description,
		Requirements: j.Requirements,
		SalaryRange:  j.SalaryRange,
		Location:     j.Location,
		HrID:         j.HrID,
		HrName:       hrName,
		Status:       j.Status,
		CreatedAt:    j.CreatedAt.Format(time.RFC3339),
		UpdatedAt:    j.UpdatedAt.Format(time.RFC3339),
	}
}

func hrNameByID(id int64) string {
	var u model.User
	db.DB.Select("username").First(&u, id)
	return u.Username
}

func (s *RecruitmentServer) CreateJob(ctx context.Context, req *pb.CreateJobRequest) (*pb.Job, error) {
	if req.Title == "" {
		return nil, fmt.Errorf("岗位名称不能为空")
	}
	job := &model.Job{
		Title:        req.Title,
		Description:  req.Description,
		Requirements: req.Requirements,
		SalaryRange:  req.SalaryRange,
		Location:     req.Location,
		HrID:         req.HrID,
		Status:       "active",
	}
	if err := db.DB.Create(job).Error; err != nil {
		return nil, fmt.Errorf("创建岗位失败: %w", err)
	}
	return jobToProto(job, hrNameByID(req.HrID)), nil
}

func (s *RecruitmentServer) UpdateJob(ctx context.Context, req *pb.UpdateJobRequest) (*pb.Job, error) {
	var job model.Job
	if err := db.DB.First(&job, req.JobID).Error; err != nil {
		return nil, fmt.Errorf("岗位不存在")
	}
	if job.HrID != req.HrID {
		return nil, fmt.Errorf("无权限修改他人岗位")
	}
	job.Title = req.Title
	job.Description = req.Description
	job.Requirements = req.Requirements
	job.SalaryRange = req.SalaryRange
	job.Location = req.Location
	if err := db.DB.Save(&job).Error; err != nil {
		return nil, fmt.Errorf("更新岗位失败: %w", err)
	}
	return jobToProto(&job, hrNameByID(req.HrID)), nil
}

func (s *RecruitmentServer) TakeDownJob(ctx context.Context, req *pb.TakeDownJobRequest) (*pb.CommonResponse, error) {
	var job model.Job
	if err := db.DB.First(&job, req.JobID).Error; err != nil {
		return nil, fmt.Errorf("岗位不存在")
	}
	if job.HrID != req.HrID {
		return nil, fmt.Errorf("无权限下架他人岗位")
	}
	if err := db.DB.Model(&job).Update("status", "inactive").Error; err != nil {
		return nil, fmt.Errorf("下架失败: %w", err)
	}
	return &pb.CommonResponse{Success: true, Message: "岗位已下架"}, nil
}

func (s *RecruitmentServer) ListJobs(ctx context.Context, req *pb.ListJobsRequest) (*pb.ListJobsResponse, error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}

	query := db.DB.Model(&model.Job{})
	if req.Status != "" {
		query = query.Where("status = ?", req.Status)
	}

	var total int64
	query.Count(&total)

	var jobs []model.Job
	if err := query.Order("created_at DESC").
		Offset(int((page - 1) * pageSize)).
		Limit(int(pageSize)).
		Find(&jobs).Error; err != nil {
		return nil, fmt.Errorf("查询岗位失败: %w", err)
	}

	protoJobs := make([]*pb.Job, 0, len(jobs))
	for i := range jobs {
		protoJobs = append(protoJobs, jobToProto(&jobs[i], hrNameByID(jobs[i].HrID)))
	}
	return &pb.ListJobsResponse{Jobs: protoJobs, Total: total}, nil
}

func (s *RecruitmentServer) GetJob(ctx context.Context, req *pb.GetJobRequest) (*pb.Job, error) {
	var job model.Job
	if err := db.DB.First(&job, req.JobID).Error; err != nil {
		return nil, fmt.Errorf("岗位不存在")
	}
	return jobToProto(&job, hrNameByID(job.HrID)), nil
}
