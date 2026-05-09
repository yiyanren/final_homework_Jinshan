# 金山招聘系统 — 完整启动部署文档

## 项目简介

双端招聘系统，采用轻量两层 gRPC 微服务架构：

- **web-gin-service**：Gin HTTP 网关，负责路由、JWT 鉴权、参数校验，所有业务通过 gRPC 调用 Logic 服务
- **logic-grpc-service**：核心业务服务，承载用户权限、岗位管理、候选人档案、OSS 签名、MySQL 读写、Eino AI 对话
- **hr-frontend**：HR 管理端（React + Vite），端口 5174
- **user-frontend**：候选人用户端（React + Vite），端口 5173

## 技术栈

| 层级     | 技术                                        |
|--------|-------------------------------------------|
| 前端     | React 18 + TypeScript + Vite + Tailwind CSS |
| 网关层   | Go + Gin + JWT                             |
| 业务层   | Go + gRPC + GORM                           |
| 通信协议 | gRPC（JSON codec）                         |
| 数据库   | MySQL 8.0                                  |
| 文件存储 | 阿里云 OSS（私有 Bucket）                   |
| AI 框架 | CloudWego Eino（Chat 模式）                 |

## 项目亮点

1. **严格两层分离**：Web 层零业务代码，所有逻辑通过 gRPC 跨进程调用 Logic 服务
2. **双角色 JWT 鉴权**：HR/候选人独立 Token，后端中间件精确拦截越权访问
3. **OSS 私有存储**：简历文件后端验证（扩展名 + Magic Number），上传至私有 Bucket，下载使用签名 URL，本地不落盘
4. **Eino AI 联动 MySQL**：每次问答前实时查询招聘数据构建上下文，问答成对持久化，刷新页面自动恢复历史
5. **严格投递前置校验**：档案完整性 + 简历存在 + 岗位有效 + 防重复，全部在后端强制校验

---

## 环境要求

- Go 1.21+
- Node.js 18+
- MySQL 8.0+
- 阿里云 OSS 账号（已创建私有 Bucket）
- 大模型 API Key（支持 OpenAI 兼容协议：字节 Ark/Doubao 等）

---

## 一、数据库初始化

```sql
CREATE DATABASE recruitment DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

> 表结构由 GORM AutoMigrate 在 logic-grpc-service 启动时自动创建，无需手动建表。

---

## 二、配置文件

### logic-grpc-service

```bash
cd final_homework/logic-grpc-service
cp config/config.yaml.example config/config.yaml
```

编辑 `config/config.yaml`，填写以下配置：

```yaml
server:
  port: ":50051"

mysql:
  dsn: "root:YOUR_PASSWORD@tcp(127.0.0.1:3306)/recruitment?charset=utf8mb4&parseTime=True&loc=Local"

oss:
  endpoint: "https://oss-cn-hangzhou.aliyuncs.com"   # 替换为你的 Bucket 所在地域
  access_key_id: "YOUR_ACCESS_KEY_ID"
  access_key_secret: "YOUR_ACCESS_KEY_SECRET"
  bucket_name: "your-private-bucket-name"
  url_expire_seconds: 3600

jwt:
  secret: "替换为随机长字符串"

ai:
  api_key: "YOUR_LLM_API_KEY"
  base_url: "https://ark.cn-beijing.volces.com/api/v3"  # 字节 Ark，或其他 OpenAI 兼容地址
  model: "ep-xxxxxxxx-xxxxx"                             # 推理接入点 ID
```

### web-gin-service

```bash
cd final_homework/web-gin-service
cp config/config.yaml.example config/config.yaml
```

编辑 `config/config.yaml`：

```yaml
server:
  port: ":8080"
  mode: "debug"

logic:
  address: "localhost:50051"

jwt:
  secret: "与 logic-grpc-service 保持完全一致"
```

> ⚠️ JWT secret 两个服务必须完全一致，否则 Web 层无法验证 Logic 层签发的 Token。

---

## 三、OSS Bucket 配置

1. 登录阿里云控制台，创建 OSS Bucket
2. **关闭**公共读权限，设置为**私有**
3. 在 RAM 控制台创建子账号，授予 OSS 读写权限，获取 AccessKey ID 和 Secret
4. 将以上信息填入 `config/config.yaml` 的 `oss` 节

---

## 四、启动顺序

### 第 1 步：启动 MySQL（确保数据库 recruitment 已创建）

### 第 2 步：启动 Logic gRPC 服务

```bash
cd final_homework/logic-grpc-service
go mod tidy
go run main.go
# 输出：Logic gRPC 服务启动，监听 :50051
```

### 第 3 步：启动 Web Gin 服务

```bash
cd final_homework/web-gin-service
go mod tidy
go run main.go
# 输出：Web Gin 服务启动，监听 :8080
```

### 第 4 步：启动候选人前端

```bash
cd final_homework/user-frontend
npm install
npm run dev
# 访问 http://localhost:5173
```

### 第 5 步：启动 HR 前端

```bash
cd final_homework/hr-frontend
npm install
npm run dev
# 访问 http://localhost:5174
```

---

## 五、功能验收清单

### 候选人端（http://localhost:5173）
- [ ] 游客可直接浏览岗位列表，无需登录
- [ ] 点击注册，填写用户名密码完成注册，自动登录跳转
- [ ] 进入「个人档案」完善姓名、电话、学历等信息并保存
- [ ] 进入「我的简历」上传 PDF/DOC/DOCX 格式简历（其他格式应被拒绝）
- [ ] 点击岗位「一键投递」，缺少档案或简历时前端提示补全
- [ ] 投递成功后重复投递应提示"已投递过"

### HR 端（http://localhost:5174）
- [ ] 登录/注册 HR 账号
- [ ] 在「岗位管理」发布新岗位
- [ ] 编辑/下架自己的岗位（无法操作他人岗位）
- [ ] 在「投递台账」查看候选人信息和简历下载链接
- [ ] 在「AI 问答」输入自然语言问题，返回真实 MySQL 数据的回答
- [ ] 刷新页面后 AI 历史记录自动恢复

---

## 六、常见问题

**Q：logic-grpc-service 启动报 OSS 连接失败**  
A：检查 `config.yaml` 中的 `endpoint`、`access_key_id`、`access_key_secret`、`bucket_name` 是否正确，Bucket 需已存在且 AccessKey 有读写权限。

**Q：AI 对话报错**  
A：检查 `ai.api_key`、`ai.base_url`、`ai.model` 配置。使用字节 Ark 时 `model` 填写推理接入点 ID（ep-xxx），`base_url` 为 `https://ark.cn-beijing.volces.com/api/v3`。

**Q：前端请求 401**  
A：确保两个服务的 `jwt.secret` 配置完全相同。

**Q：上传简历失败"文件头校验失败"**  
A：确保上传的文件确实是 PDF/DOC/DOCX 格式，不能将其他格式改扩展名后上传。

**Q：go mod tidy 报找不到依赖**  
A：确保 Go 版本 ≥ 1.21，并设置 GOPROXY：
```bash
go env -w GOPROXY=https://goproxy.cn,direct
```
