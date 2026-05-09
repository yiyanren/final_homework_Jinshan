# API 接口文档

**Base URL**：`http://localhost:8080/api`  
**认证方式**：JWT Bearer Token（在 HTTP Header `Authorization: Bearer <token>` 中携带）  
**数据格式**：JSON（Content-Type: application/json）  
**文件上传**：multipart/form-data

---

## 通用响应格式

**成功**
```json
{ "field": "value" }
```

**失败**
```json
{ "error": "错误说明" }
```

---

## 一、认证接口（公开，无需 Token）

### 1.1 注册

**POST** `/auth/register`

**请求体**
```json
{
  "username": "alice",
  "password": "123456",
  "role": "candidate"   // "hr" | "candidate"
}
```

**响应 200**
```json
{
  "token": "eyJhbGci...",
  "user_id": 1,
  "role": "candidate",
  "username": "alice"
}
```

**错误**：400 用户名已存在 / 参数错误

---

### 1.2 登录

**POST** `/auth/login`

**请求体**
```json
{
  "username": "alice",
  "password": "123456",
  "role": "candidate"
}
```

**响应 200**（同注册）

**错误**：401 账号不存在或密码错误

---

## 二、岗位接口

### 2.1 获取岗位列表（公开）

**GET** `/jobs?page=1&page_size=10&status=active`

| 参数      | 类型   | 说明                        |
|---------|------|---------------------------|
| page    | int  | 页码，默认 1                 |
| page_size| int | 每页数量，默认 10             |
| status  | string| 筛选状态（留空返回全部）     |

**响应 200**
```json
{
  "jobs": [
    {
      "id": 1,
      "title": "高级 Go 工程师",
      "description": "...",
      "requirements": "...",
      "salary_range": "20k-35k",
      "location": "北京·朝阳区",
      "hr_id": 2,
      "hr_name": "hr_alice",
      "status": "active",
      "created_at": "2024-01-01T10:00:00Z",
      "updated_at": "2024-01-01T10:00:00Z"
    }
  ],
  "total": 42
}
```

---

### 2.2 获取岗位详情（公开）

**GET** `/jobs/:id`

**响应 200**：单个 Job 对象（同上）  
**错误**：404

---

### 2.3 发布岗位（HR）

**POST** `/hr/jobs`  
**需要**：HR Token

**请求体**
```json
{
  "title": "产品经理",
  "description": "负责产品规划...",
  "requirements": "3年以上经验...",
  "salary_range": "15k-25k",
  "location": "上海·浦东新区"
}
```

**响应 200**：Job 对象

---

### 2.4 编辑岗位（HR）

**PUT** `/hr/jobs/:id`  
**需要**：HR Token，且必须是岗位创建者

**请求体**：同发布  
**响应 200**：更新后的 Job 对象  
**错误**：403 无权限 / 404

---

### 2.5 下架岗位（HR）

**PATCH** `/hr/jobs/:id/takedown`  
**需要**：HR Token，且必须是岗位创建者

**响应 200**
```json
{ "success": true, "message": "岗位已下架" }
```

---

## 三、候选人档案接口

### 3.1 获取个人档案（候选人）

**GET** `/candidate/profile`  
**需要**：Candidate Token

**响应 200**
```json
{
  "id": 1,
  "user_id": 5,
  "name": "张三",
  "phone": "13800000000",
  "education": "本科",
  "university": "北京大学",
  "work_experience": "2年 Go 开发经验...",
  "skills": "Go, MySQL, Docker",
  "has_resume": true
}
```

---

### 3.2 更新个人档案（候选人）

**PUT** `/candidate/profile`  
**需要**：Candidate Token

**请求体**
```json
{
  "name": "张三",
  "phone": "13800000000",
  "education": "本科",
  "university": "北京大学",
  "work_experience": "2年 Go 后端开发...",
  "skills": "Go, MySQL, Redis, Docker"
}
```

**响应 200**：更新后的 CandidateProfile 对象

---

## 四、简历接口

### 4.1 上传简历（候选人）

**POST** `/candidate/resume`  
**需要**：Candidate Token  
**Content-Type**：multipart/form-data

| 字段  | 类型 | 说明                                |
|-----|----|------------------------------------|
| file| File| 简历文件，仅支持 PDF/DOC/DOCX，≤20MB |

**后端校验**：
1. 文件扩展名（pdf/doc/docx）
2. 文件头 Magic Number（PDF: `%PDF`；DOC: `D0 CF 11 E0`；DOCX: `PK 03 04`）
3. 文件大小 ≤ 20MB

**响应 200**
```json
{ "message": "简历上传成功" }
```

**错误**：400 格式不支持 / 文件头校验失败

---

### 4.2 获取简历下载链接（候选人）

**GET** `/candidate/resume/url`  
**需要**：Candidate Token

**响应 200**
```json
{
  "download_url": "https://oss.aliyuncs.com/...(带签名的临时URL，1小时有效)",
  "file_name": "张三简历.pdf",
  "has_resume": true
}
```

---

### 4.3 获取候选人简历下载链接（HR）

**GET** `/hr/candidates/:id/resume`  
**需要**：HR Token

`:id` = 候选人 user_id

**响应 200**：同 4.2

---

## 五、投递接口

### 5.1 投递岗位（候选人）

**POST** `/candidate/apply`  
**需要**：Candidate Token

**请求体**
```json
{ "job_id": 3 }
```

**后端校验**（按顺序）：
1. 候选人档案已填写（name/phone/education 非空）
2. 候选人已上传简历
3. 岗位存在且状态为 active
4. 未重复投递

**响应 200**
```json
{ "success": true, "message": "投递成功" }
```

**错误**：400 + 具体原因（请先完善档案 / 请先上传简历 / 已投递）

---

### 5.2 查看投递列表（HR）

**GET** `/hr/applications?job_id=&page=1&page_size=10`  
**需要**：HR Token

| 参数      | 类型  | 说明                       |
|---------|-----|--------------------------|
| job_id  | int | 按岗位筛选（0 或留空=全部）  |
| page    | int | 页码                       |
| page_size| int| 每页数量                   |

**响应 200**
```json
{
  "applications": [
    {
      "id": 1,
      "job_id": 3,
      "job_title": "高级 Go 工程师",
      "candidate_id": 5,
      "candidate_name": "张三",
      "phone": "13800000000",
      "education": "本科",
      "university": "北京大学",
      "work_experience": "...",
      "skills": "Go, MySQL",
      "resume_download_url": "https://oss.aliyuncs.com/...（临时签名URL）",
      "applied_at": "2024-01-15T09:30:00Z"
    }
  ],
  "total": 28
}
```

**说明**：HR 只能看到自己岗位下的投递，跨 HR 数据隔离。

---

## 六、AI 对话接口（HR）

### 6.1 发送消息

**POST** `/hr/ai/chat`  
**需要**：HR Token

**请求体**
```json
{ "message": "各岗位分别收到多少投递？" }
```

**后端流程**：
1. 从 MySQL 查询真实业务数据（总投递数、各岗位投递数、学历分布等）
2. 拼装系统上下文 + 历史对话 + 本次问题
3. 调用 Eino Chat 推送大模型
4. 将问题和回答成对写入 `ai_conversations` 表

**响应 200**
```json
{ "reply": "目前您名下共有 3 个岗位，分别收到：高级Go工程师 15人，产品经理 8人，前端工程师 5人。" }
```

---

### 6.2 获取历史记录

**GET** `/hr/ai/history`  
**需要**：HR Token

**响应 200**
```json
{
  "messages": [
    { "role": "user",      "content": "投递总人数？", "created_at": "2024-01-15T09:00:00Z" },
    { "role": "assistant", "content": "共收到 28 份投递。", "created_at": "2024-01-15T09:00:01Z" }
  ]
}
```

**说明**：返回该 HR 账号的全部历史记录，前端加载后即可恢复对话上下文。

---

## 七、错误码一览

| HTTP 状态码 | 含义                        |
|------------|---------------------------|
| 200        | 成功                        |
| 400        | 请求参数错误 / 业务校验失败   |
| 401        | 未登录或 Token 过期/无效     |
| 403        | 权限不足（角色不匹配）        |
| 404        | 资源不存在                   |
| 500        | 服务器内部错误               |
