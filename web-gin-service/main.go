package main

import (
	"log"
	"os"

	"web-gin-service/config"
	"web-gin-service/handler"
	"web-gin-service/middleware"
	"web-gin-service/pb"
	"web-gin-service/router"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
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

	// ── gRPC connection to Logic service ──────────────────────────────────────
	conn, err := grpc.Dial(
		cfg.Logic.Address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(
			grpc.MaxCallRecvMsgSize(32*1024*1024),
			grpc.MaxCallSendMsgSize(32*1024*1024),
		),
	)
	if err != nil {
		log.Fatalf("连接 Logic 服务失败: %v", err)
	}
	defer conn.Close()

	handler.GrpcClient = pb.NewRecruitmentServiceClient(conn)
	log.Printf("已连接 Logic 服务: %s", cfg.Logic.Address)

	// ── JWT middleware secret ─────────────────────────────────────────────────
	middleware.SetJWTSecret(cfg.JWT.Secret)

	// ── Gin HTTP server ───────────────────────────────────────────────────────
	gin.SetMode(cfg.Server.Mode)
	r := gin.Default()
	r.MaxMultipartMemory = 32 << 20 // 32 MB for file uploads

	router.Setup(r)

	log.Printf("Web Gin 服务启动，监听 %s", cfg.Server.Port)
	if err := r.Run(cfg.Server.Port); err != nil {
		log.Fatalf("HTTP 服务启动失败: %v", err)
	}
}
