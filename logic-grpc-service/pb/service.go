package pb

import (
	"context"

	"google.golang.org/grpc"
)

// FullMethodName constants
const (
	MethodRegister         = "/recruitment.RecruitmentService/Register"
	MethodLogin            = "/recruitment.RecruitmentService/Login"
	MethodCreateJob        = "/recruitment.RecruitmentService/CreateJob"
	MethodUpdateJob        = "/recruitment.RecruitmentService/UpdateJob"
	MethodTakeDownJob      = "/recruitment.RecruitmentService/TakeDownJob"
	MethodListJobs         = "/recruitment.RecruitmentService/ListJobs"
	MethodGetJob           = "/recruitment.RecruitmentService/GetJob"
	MethodGetProfile       = "/recruitment.RecruitmentService/GetProfile"
	MethodUpdateProfile    = "/recruitment.RecruitmentService/UpdateProfile"
	MethodUploadResume     = "/recruitment.RecruitmentService/UploadResume"
	MethodGetDownloadURL   = "/recruitment.RecruitmentService/GetDownloadURL"
	MethodApply            = "/recruitment.RecruitmentService/Apply"
	MethodListApplications = "/recruitment.RecruitmentService/ListApplications"
	MethodChat             = "/recruitment.RecruitmentService/Chat"
	MethodGetChatHistory   = "/recruitment.RecruitmentService/GetChatHistory"
)

// ─── Server Interface ─────────────────────────────────────────────────────────

type RecruitmentServiceServer interface {
	Register(context.Context, *RegisterRequest) (*AuthResponse, error)
	Login(context.Context, *LoginRequest) (*AuthResponse, error)

	CreateJob(context.Context, *CreateJobRequest) (*Job, error)
	UpdateJob(context.Context, *UpdateJobRequest) (*Job, error)
	TakeDownJob(context.Context, *TakeDownJobRequest) (*CommonResponse, error)
	ListJobs(context.Context, *ListJobsRequest) (*ListJobsResponse, error)
	GetJob(context.Context, *GetJobRequest) (*Job, error)

	GetProfile(context.Context, *GetProfileRequest) (*CandidateProfile, error)
	UpdateProfile(context.Context, *UpdateProfileRequest) (*CandidateProfile, error)

	UploadResume(context.Context, *UploadResumeRequest) (*UploadResumeResponse, error)
	GetDownloadURL(context.Context, *GetDownloadURLRequest) (*GetDownloadURLResponse, error)

	Apply(context.Context, *ApplyRequest) (*CommonResponse, error)
	ListApplications(context.Context, *ListApplicationsRequest) (*ListApplicationsResponse, error)

	Chat(context.Context, *ChatRequest) (*ChatResponse, error)
	GetChatHistory(context.Context, *GetChatHistoryRequest) (*GetChatHistoryResponse, error)
}

// ─── Client Interface ─────────────────────────────────────────────────────────

type RecruitmentServiceClient interface {
	Register(ctx context.Context, in *RegisterRequest, opts ...grpc.CallOption) (*AuthResponse, error)
	Login(ctx context.Context, in *LoginRequest, opts ...grpc.CallOption) (*AuthResponse, error)

	CreateJob(ctx context.Context, in *CreateJobRequest, opts ...grpc.CallOption) (*Job, error)
	UpdateJob(ctx context.Context, in *UpdateJobRequest, opts ...grpc.CallOption) (*Job, error)
	TakeDownJob(ctx context.Context, in *TakeDownJobRequest, opts ...grpc.CallOption) (*CommonResponse, error)
	ListJobs(ctx context.Context, in *ListJobsRequest, opts ...grpc.CallOption) (*ListJobsResponse, error)
	GetJob(ctx context.Context, in *GetJobRequest, opts ...grpc.CallOption) (*Job, error)

	GetProfile(ctx context.Context, in *GetProfileRequest, opts ...grpc.CallOption) (*CandidateProfile, error)
	UpdateProfile(ctx context.Context, in *UpdateProfileRequest, opts ...grpc.CallOption) (*CandidateProfile, error)

	UploadResume(ctx context.Context, in *UploadResumeRequest, opts ...grpc.CallOption) (*UploadResumeResponse, error)
	GetDownloadURL(ctx context.Context, in *GetDownloadURLRequest, opts ...grpc.CallOption) (*GetDownloadURLResponse, error)

	Apply(ctx context.Context, in *ApplyRequest, opts ...grpc.CallOption) (*CommonResponse, error)
	ListApplications(ctx context.Context, in *ListApplicationsRequest, opts ...grpc.CallOption) (*ListApplicationsResponse, error)

	Chat(ctx context.Context, in *ChatRequest, opts ...grpc.CallOption) (*ChatResponse, error)
	GetChatHistory(ctx context.Context, in *GetChatHistoryRequest, opts ...grpc.CallOption) (*GetChatHistoryResponse, error)
}

// ─── Client Implementation ────────────────────────────────────────────────────

type recruitmentServiceClient struct{ cc grpc.ClientConnInterface }

func NewRecruitmentServiceClient(cc grpc.ClientConnInterface) RecruitmentServiceClient {
	return &recruitmentServiceClient{cc}
}

func invoke[Req, Resp any](ctx context.Context, cc grpc.ClientConnInterface, method string, in *Req, opts []grpc.CallOption) (*Resp, error) {
	out := new(Resp)
	if err := cc.Invoke(ctx, method, in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *recruitmentServiceClient) Register(ctx context.Context, in *RegisterRequest, opts ...grpc.CallOption) (*AuthResponse, error) {
	return invoke[RegisterRequest, AuthResponse](ctx, c.cc, MethodRegister, in, opts)
}
func (c *recruitmentServiceClient) Login(ctx context.Context, in *LoginRequest, opts ...grpc.CallOption) (*AuthResponse, error) {
	return invoke[LoginRequest, AuthResponse](ctx, c.cc, MethodLogin, in, opts)
}
func (c *recruitmentServiceClient) CreateJob(ctx context.Context, in *CreateJobRequest, opts ...grpc.CallOption) (*Job, error) {
	return invoke[CreateJobRequest, Job](ctx, c.cc, MethodCreateJob, in, opts)
}
func (c *recruitmentServiceClient) UpdateJob(ctx context.Context, in *UpdateJobRequest, opts ...grpc.CallOption) (*Job, error) {
	return invoke[UpdateJobRequest, Job](ctx, c.cc, MethodUpdateJob, in, opts)
}
func (c *recruitmentServiceClient) TakeDownJob(ctx context.Context, in *TakeDownJobRequest, opts ...grpc.CallOption) (*CommonResponse, error) {
	return invoke[TakeDownJobRequest, CommonResponse](ctx, c.cc, MethodTakeDownJob, in, opts)
}
func (c *recruitmentServiceClient) ListJobs(ctx context.Context, in *ListJobsRequest, opts ...grpc.CallOption) (*ListJobsResponse, error) {
	return invoke[ListJobsRequest, ListJobsResponse](ctx, c.cc, MethodListJobs, in, opts)
}
func (c *recruitmentServiceClient) GetJob(ctx context.Context, in *GetJobRequest, opts ...grpc.CallOption) (*Job, error) {
	return invoke[GetJobRequest, Job](ctx, c.cc, MethodGetJob, in, opts)
}
func (c *recruitmentServiceClient) GetProfile(ctx context.Context, in *GetProfileRequest, opts ...grpc.CallOption) (*CandidateProfile, error) {
	return invoke[GetProfileRequest, CandidateProfile](ctx, c.cc, MethodGetProfile, in, opts)
}
func (c *recruitmentServiceClient) UpdateProfile(ctx context.Context, in *UpdateProfileRequest, opts ...grpc.CallOption) (*CandidateProfile, error) {
	return invoke[UpdateProfileRequest, CandidateProfile](ctx, c.cc, MethodUpdateProfile, in, opts)
}
func (c *recruitmentServiceClient) UploadResume(ctx context.Context, in *UploadResumeRequest, opts ...grpc.CallOption) (*UploadResumeResponse, error) {
	return invoke[UploadResumeRequest, UploadResumeResponse](ctx, c.cc, MethodUploadResume, in, opts)
}
func (c *recruitmentServiceClient) GetDownloadURL(ctx context.Context, in *GetDownloadURLRequest, opts ...grpc.CallOption) (*GetDownloadURLResponse, error) {
	return invoke[GetDownloadURLRequest, GetDownloadURLResponse](ctx, c.cc, MethodGetDownloadURL, in, opts)
}
func (c *recruitmentServiceClient) Apply(ctx context.Context, in *ApplyRequest, opts ...grpc.CallOption) (*CommonResponse, error) {
	return invoke[ApplyRequest, CommonResponse](ctx, c.cc, MethodApply, in, opts)
}
func (c *recruitmentServiceClient) ListApplications(ctx context.Context, in *ListApplicationsRequest, opts ...grpc.CallOption) (*ListApplicationsResponse, error) {
	return invoke[ListApplicationsRequest, ListApplicationsResponse](ctx, c.cc, MethodListApplications, in, opts)
}
func (c *recruitmentServiceClient) Chat(ctx context.Context, in *ChatRequest, opts ...grpc.CallOption) (*ChatResponse, error) {
	return invoke[ChatRequest, ChatResponse](ctx, c.cc, MethodChat, in, opts)
}
func (c *recruitmentServiceClient) GetChatHistory(ctx context.Context, in *GetChatHistoryRequest, opts ...grpc.CallOption) (*GetChatHistoryResponse, error) {
	return invoke[GetChatHistoryRequest, GetChatHistoryResponse](ctx, c.cc, MethodGetChatHistory, in, opts)
}

// ─── Server Registration ──────────────────────────────────────────────────────

func RegisterRecruitmentServiceServer(s *grpc.Server, srv RecruitmentServiceServer) {
	s.RegisterService(&recruitmentServiceDesc, srv)
}

func mkHandler[Req any](method string, fn func(interface{}, context.Context, *Req) (interface{}, error)) grpc.MethodDesc {
	return grpc.MethodDesc{
		MethodName: method,
		Handler: func(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
			in := new(Req)
			if err := dec(in); err != nil {
				return nil, err
			}
			if interceptor == nil {
				return fn(srv, ctx, in)
			}
			info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/recruitment.RecruitmentService/" + method}
			return interceptor(ctx, in, info, func(ctx context.Context, req interface{}) (interface{}, error) {
				return fn(srv, ctx, req.(*Req))
			})
		},
	}
}

var recruitmentServiceDesc = grpc.ServiceDesc{
	ServiceName: "recruitment.RecruitmentService",
	HandlerType: (*RecruitmentServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		mkHandler("Register", func(srv interface{}, ctx context.Context, in *RegisterRequest) (interface{}, error) {
			return srv.(RecruitmentServiceServer).Register(ctx, in)
		}),
		mkHandler("Login", func(srv interface{}, ctx context.Context, in *LoginRequest) (interface{}, error) {
			return srv.(RecruitmentServiceServer).Login(ctx, in)
		}),
		mkHandler("CreateJob", func(srv interface{}, ctx context.Context, in *CreateJobRequest) (interface{}, error) {
			return srv.(RecruitmentServiceServer).CreateJob(ctx, in)
		}),
		mkHandler("UpdateJob", func(srv interface{}, ctx context.Context, in *UpdateJobRequest) (interface{}, error) {
			return srv.(RecruitmentServiceServer).UpdateJob(ctx, in)
		}),
		mkHandler("TakeDownJob", func(srv interface{}, ctx context.Context, in *TakeDownJobRequest) (interface{}, error) {
			return srv.(RecruitmentServiceServer).TakeDownJob(ctx, in)
		}),
		mkHandler("ListJobs", func(srv interface{}, ctx context.Context, in *ListJobsRequest) (interface{}, error) {
			return srv.(RecruitmentServiceServer).ListJobs(ctx, in)
		}),
		mkHandler("GetJob", func(srv interface{}, ctx context.Context, in *GetJobRequest) (interface{}, error) {
			return srv.(RecruitmentServiceServer).GetJob(ctx, in)
		}),
		mkHandler("GetProfile", func(srv interface{}, ctx context.Context, in *GetProfileRequest) (interface{}, error) {
			return srv.(RecruitmentServiceServer).GetProfile(ctx, in)
		}),
		mkHandler("UpdateProfile", func(srv interface{}, ctx context.Context, in *UpdateProfileRequest) (interface{}, error) {
			return srv.(RecruitmentServiceServer).UpdateProfile(ctx, in)
		}),
		mkHandler("UploadResume", func(srv interface{}, ctx context.Context, in *UploadResumeRequest) (interface{}, error) {
			return srv.(RecruitmentServiceServer).UploadResume(ctx, in)
		}),
		mkHandler("GetDownloadURL", func(srv interface{}, ctx context.Context, in *GetDownloadURLRequest) (interface{}, error) {
			return srv.(RecruitmentServiceServer).GetDownloadURL(ctx, in)
		}),
		mkHandler("Apply", func(srv interface{}, ctx context.Context, in *ApplyRequest) (interface{}, error) {
			return srv.(RecruitmentServiceServer).Apply(ctx, in)
		}),
		mkHandler("ListApplications", func(srv interface{}, ctx context.Context, in *ListApplicationsRequest) (interface{}, error) {
			return srv.(RecruitmentServiceServer).ListApplications(ctx, in)
		}),
		mkHandler("Chat", func(srv interface{}, ctx context.Context, in *ChatRequest) (interface{}, error) {
			return srv.(RecruitmentServiceServer).Chat(ctx, in)
		}),
		mkHandler("GetChatHistory", func(srv interface{}, ctx context.Context, in *GetChatHistoryRequest) (interface{}, error) {
			return srv.(RecruitmentServiceServer).GetChatHistory(ctx, in)
		}),
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "recruitment.proto",
}
