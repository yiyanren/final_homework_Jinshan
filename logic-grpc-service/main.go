package main

import (
	"context"
	"log"
	"net"
	"os"

	"logic-grpc-service/config"
	"logic-grpc-service/internal/ai"
	"logic-grpc-service/internal/db"
	ossClient "logic-grpc-service/internal/oss"
	"logic-grpc-service/internal/service"
	"logic-grpc-service/pb"

	"google.golang.org/grpc"
)

func main() {
	cfgPath := "config/config.yaml"
	if len(os.Args) > 1 {
		cfgPath = os.Args[1]
	}

	if err := config.Load(cfgPath); err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	cfg := config.Global

	// ── MySQL ─────────────────────────────────────────────────────────────────
	if err := db.Init(cfg.MySQL.DSN); err != nil {
		log.Fatalf("MySQL 初始化失败: %v", err)
	}
	log.Println("MySQL 连接成功，表结构已同步")

	// ── OSS ───────────────────────────────────────────────────────────────────
	if err := ossClient.Init(
		cfg.OSS.Endpoint,
		cfg.OSS.AccessKeyID,
		cfg.OSS.AccessKeySecret,
		cfg.OSS.BucketName,
		cfg.OSS.URLExpireSeconds,
	); err != nil {
		log.Fatalf("OSS 初始化失败: %v", err)
	}
	log.Println("OSS 连接成功")

	// ── Eino AI ───────────────────────────────────────────────────────────────
	if err := ai.Init(context.Background(), cfg.AI.APIKey, cfg.AI.BaseURL, cfg.AI.Model); err != nil {
		log.Fatalf("Eino AI 初始化失败: %v", err)
	}
	log.Println("Eino AI 初始化成功")

	// ── JWT Secret ────────────────────────────────────────────────────────────
	service.SetJWTSecret(cfg.JWT.Secret)

	// ── gRPC Server ───────────────────────────────────────────────────────────
	lis, err := net.Listen("tcp", cfg.Server.Port)
	if err != nil {
		log.Fatalf("监听端口失败 %s: %v", cfg.Server.Port, err)
	}

	grpcServer := grpc.NewServer(
		grpc.MaxRecvMsgSize(32*1024*1024), // 32 MB for resume file data
		grpc.MaxSendMsgSize(32*1024*1024),
	)
	pb.RegisterRecruitmentServiceServer(grpcServer, &service.RecruitmentServer{})

	log.Printf("Logic gRPC 服务启动，监听 %s", cfg.Server.Port)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("gRPC Serve 失败: %v", err)
	}
}
