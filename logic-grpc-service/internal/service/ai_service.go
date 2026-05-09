package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	aiClient "logic-grpc-service/internal/ai"
	"logic-grpc-service/internal/db"
	"logic-grpc-service/internal/model"
	"logic-grpc-service/pb"

	"github.com/cloudwego/eino/schema"
)

const systemPromptTemplate = `你是一位专业的 HR 数据分析助手，帮助 HR 管理员查询和分析招聘数据。
以下是当前系统的真实招聘统计数据：

%s

请根据以上数据，用简洁、友好的中文回答 HR 的问题。
如果问题超出数据范围，请礼貌地说明。`

// buildBusinessContext queries MySQL and assembles a business data context string.
func buildBusinessContext(hrID int64) string {
	var sb strings.Builder

	// Total applications across all jobs by this HR
	var totalApps int64
	db.DB.Model(&model.Application{}).
		Joins("JOIN jobs ON jobs.id = applications.job_id").
		Where("jobs.hr_id = ?", hrID).
		Count(&totalApps)
	sb.WriteString(fmt.Sprintf("- 所有岗位总投递人数：%d\n", totalApps))

	// Per-job statistics
	type jobStat struct {
		Title string
		Count int64
	}
	var jobs []model.Job
	db.DB.Where("hr_id = ?", hrID).Find(&jobs)

	sb.WriteString("- 各岗位投递统计：\n")
	for _, job := range jobs {
		var cnt int64
		db.DB.Model(&model.Application{}).Where("job_id = ?", job.ID).Count(&cnt)
		sb.WriteString(fmt.Sprintf("  · [%s] 状态:%s 投递人数:%d\n", job.Title, job.Status, cnt))
	}

	// Active job count
	var activeCount int64
	db.DB.Model(&model.Job{}).Where("hr_id = ? AND status = 'active'", hrID).Count(&activeCount)
	sb.WriteString(fmt.Sprintf("- 当前在招岗位数：%d\n", activeCount))

	// Candidate education distribution (across HR's jobs)
	type eduStat struct {
		Education string
		Count     int64
	}
	var eduStats []eduStat
	db.DB.Raw(`
		SELECT cp.education, COUNT(*) as count
		FROM applications a
		JOIN jobs j ON j.id = a.job_id
		JOIN candidate_profiles cp ON cp.user_id = a.candidate_id
		WHERE j.hr_id = ?
		GROUP BY cp.education
	`, hrID).Scan(&eduStats)
	if len(eduStats) > 0 {
		sb.WriteString("- 投递候选人学历分布：\n")
		for _, e := range eduStats {
			sb.WriteString(fmt.Sprintf("  · %s: %d人\n", e.Education, e.Count))
		}
	}

	return sb.String()
}

func (s *RecruitmentServer) Chat(ctx context.Context, req *pb.ChatRequest) (*pb.ChatResponse, error) {
	if req.Message == "" {
		return nil, fmt.Errorf("消息不能为空")
	}

	// Load recent conversation history from MySQL (last 20 messages)
	var convs []model.AIConversation
	db.DB.Where("hr_id = ?", req.HrID).
		Order("created_at ASC").
		Limit(20).
		Find(&convs)

	history := make([]*schema.Message, 0, len(convs))
	for _, c := range convs {
		switch c.Role {
		case "user":
			history = append(history, schema.UserMessage(c.Content))
		case "assistant":
			history = append(history, schema.AssistantMessage(c.Content, nil))
		}
	}

	// Build business context from real MySQL data
	businessCtx := buildBusinessContext(req.HrID)
	systemPrompt := fmt.Sprintf(systemPromptTemplate, businessCtx)

	// Call Eino
	reply, err := aiClient.Global.Chat(ctx, systemPrompt, history, req.Message)
	if err != nil {
		return nil, fmt.Errorf("AI 调用失败: %w", err)
	}

	now := time.Now()

	// Persist question and answer to MySQL
	db.DB.Create(&model.AIConversation{HrID: req.HrID, Role: "user", Content: req.Message, CreatedAt: now})
	db.DB.Create(&model.AIConversation{HrID: req.HrID, Role: "assistant", Content: reply, CreatedAt: now.Add(time.Millisecond)})

	return &pb.ChatResponse{Reply: reply}, nil
}

func (s *RecruitmentServer) GetChatHistory(ctx context.Context, req *pb.GetChatHistoryRequest) (*pb.GetChatHistoryResponse, error) {
	var convs []model.AIConversation
	if err := db.DB.Where("hr_id = ?", req.HrID).
		Order("created_at ASC").
		Find(&convs).Error; err != nil {
		return nil, fmt.Errorf("查询历史记录失败: %w", err)
	}

	msgs := make([]*pb.ConversationMessage, 0, len(convs))
	for _, c := range convs {
		msgs = append(msgs, &pb.ConversationMessage{
			Role:      c.Role,
			Content:   c.Content,
			CreatedAt: c.CreatedAt.Format(time.RFC3339),
		})
	}
	return &pb.GetChatHistoryResponse{Messages: msgs}, nil
}
