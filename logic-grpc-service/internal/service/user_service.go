package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"logic-grpc-service/internal/db"
	"logic-grpc-service/internal/model"
	"logic-grpc-service/pb"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var jwtSecret []byte

func SetJWTSecret(secret string) {
	jwtSecret = []byte(secret)
}

func (s *RecruitmentServer) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.AuthResponse, error) {
	if req.Username == "" || req.Password == "" {
		return nil, fmt.Errorf("用户名和密码不能为空")
	}
	if req.Role != "hr" && req.Role != "candidate" {
		return nil, fmt.Errorf("角色必须是 hr 或 candidate")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("密码加密失败: %w", err)
	}

	user := &model.User{
		Username:     req.Username,
		PasswordHash: string(hash),
		Role:         req.Role,
		CreatedAt:    time.Now(),
	}
	if err := db.DB.Create(user).Error; err != nil {
		return nil, fmt.Errorf("用户名已存在或创建失败: %w", err)
	}

	// For candidates, pre-create an empty profile
	if req.Role == "candidate" {
		profile := &model.CandidateProfile{UserID: user.ID}
		db.DB.Create(profile) //nolint:errcheck
	}

	token, err := generateToken(user.ID, user.Role)
	if err != nil {
		return nil, err
	}
	return &pb.AuthResponse{Token: token, UserID: user.ID, Role: user.Role, Username: user.Username}, nil
}

func (s *RecruitmentServer) Login(ctx context.Context, req *pb.LoginRequest) (*pb.AuthResponse, error) {
	if req.Username == "" || req.Password == "" {
		return nil, fmt.Errorf("用户名和密码不能为空")
	}

	var user model.User
	if err := db.DB.Where("username = ? AND role = ?", req.Username, req.Role).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("账号不存在")
		}
		return nil, fmt.Errorf("查询失败: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, fmt.Errorf("密码错误")
	}

	token, err := generateToken(user.ID, user.Role)
	if err != nil {
		return nil, err
	}
	return &pb.AuthResponse{Token: token, UserID: user.ID, Role: user.Role, Username: user.Username}, nil
}

func generateToken(userID int64, role string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"role":    role,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}
