package handler

import "web-gin-service/pb"

// GrpcClient is the shared gRPC client used by all handlers.
// It is initialised in main.go before the HTTP server starts.
var GrpcClient pb.RecruitmentServiceClient
