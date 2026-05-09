# 数据库设计文档

数据库：MySQL 8.0+  
字符集：utf8mb4  
排序规则：utf8mb4_unicode_ci

---

## 1. users（用户账号表）

存储 HR 和候选人两种角色的账号信息。

| 字段名         | 类型         | 约束                          | 说明                  |
|--------------|------------|-------------------------------|---------------------|
| id           | BIGINT     | PK, AUTO_INCREMENT            | 用户 ID              |
| username     | VARCHAR(64)| NOT NULL, UNIQUE              | 用户名（全局唯一）     |
| password_hash| VARCHAR(128)| NOT NULL                     | bcrypt 加密密码       |
| role         | VARCHAR(16)| NOT NULL                      | 角色：`hr` / `candidate` |
| created_at   | DATETIME   | NOT NULL                      | 注册时间              |

**索引**：
- PRIMARY KEY (`id`)
- UNIQUE INDEX `idx_username` (`username`)

**说明**：HR 和候选人公用此表，通过 `role` 字段区分。注册时同一用户名不同角色允许共存（username 全局唯一，注册时确保不重复）。

---

## 2. jobs（招聘岗位表）

HR 发布的招聘岗位，每个岗位归属唯一 HR 账号。

| 字段名        | 类型          | 约束                  | 说明                    |
|-------------|-------------|----------------------|-------------------------|
| id          | BIGINT      | PK, AUTO_INCREMENT   | 岗位 ID                 |
| title       | VARCHAR(128)| NOT NULL             | 岗位名称                 |
| description | TEXT        |                      | 岗位描述                 |
| requirements| TEXT        |                      | 任职要求                 |
| salary_range| VARCHAR(64) |                      | 薪资范围（如 15k-25k）  |
| location    | VARCHAR(64) |                      | 工作地点                 |
| hr_id       | BIGINT      | NOT NULL, FK→users.id| 发布该岗位的 HR 用户 ID  |
| status      | VARCHAR(16) | DEFAULT 'active'     | 状态：`active`/`inactive`|
| created_at  | DATETIME    | NOT NULL             | 创建时间                 |
| updated_at  | DATETIME    | NOT NULL             | 最后更新时间             |

**索引**：
- PRIMARY KEY (`id`)
- INDEX `idx_hr_id` (`hr_id`)

**权限规则**：HR 只能编辑/下架自己（`hr_id = 当前用户ID`）创建的岗位。

---

## 3. candidate_profiles（候选人结构化档案表）

候选人的个人结构化信息，与 users 表 1:1 关联。

| 字段名          | 类型          | 约束                   | 说明                   |
|---------------|-------------|------------------------|----------------------|
| id            | BIGINT      | PK, AUTO_INCREMENT     | 档案 ID               |
| user_id       | BIGINT      | NOT NULL, UNIQUE, FK→users.id | 候选人用户 ID    |
| name          | VARCHAR(64) |                        | 姓名（必填才允许投递）   |
| phone         | VARCHAR(32) |                        | 联系电话               |
| education     | VARCHAR(32) |                        | 最高学历               |
| university    | VARCHAR(128)|                        | 毕业院校               |
| work_experience| TEXT       |                        | 工作/项目经历          |
| skills        | TEXT        |                        | 核心技能标签           |
| created_at    | DATETIME    | NOT NULL               | 创建时间               |
| updated_at    | DATETIME    | NOT NULL               | 最后更新时间           |

**索引**：
- PRIMARY KEY (`id`)
- UNIQUE INDEX `idx_user_id` (`user_id`)

**说明**：候选人注册时自动创建空档案行，后续前端编辑补全。

---

## 4. resumes（简历 OSS 元数据表）

存储上传至私有 OSS 的简历文件元信息，不保存文件本体。一个候选人只有一份最新简历（覆盖更新）。

| 字段名       | 类型          | 约束                          | 说明                    |
|------------|-------------|------------------------------|------------------------|
| id         | BIGINT      | PK, AUTO_INCREMENT           | 记录 ID                |
| candidate_id| BIGINT     | NOT NULL, UNIQUE, FK→users.id| 候选人用户 ID           |
| object_key | VARCHAR(256)| NOT NULL                     | OSS 对象 Key           |
| file_name  | VARCHAR(256)|                              | 原始文件名              |
| file_size  | BIGINT      |                              | 文件大小（字节）        |
| uploaded_at| DATETIME    | NOT NULL                     | 上传时间               |

**索引**：
- PRIMARY KEY (`id`)
- UNIQUE INDEX `idx_candidate_id` (`candidate_id`)

**说明**：
- `object_key` 格式：`resumes/{candidate_id}/{timestamp}_{filename}`
- 下载时动态生成有时效的 OSS 预签名 URL，不暴露真实存储路径。

---

## 5. applications（岗位投递关联表）

候选人对岗位的投递记录，防止重复投递。

| 字段名       | 类型    | 约束                             | 说明                    |
|------------|-------|----------------------------------|------------------------|
| id         | BIGINT| PK, AUTO_INCREMENT               | 投递记录 ID             |
| job_id     | BIGINT| NOT NULL, FK→jobs.id             | 岗位 ID                |
| candidate_id| BIGINT| NOT NULL, FK→users.id           | 候选人用户 ID           |
| status     | VARCHAR(32)| DEFAULT 'pending'           | 投递状态（预留扩展）    |
| applied_at | DATETIME| NOT NULL                       | 投递时间               |

**索引**：
- PRIMARY KEY (`id`)
- UNIQUE INDEX `idx_job_candidate` (`job_id`, `candidate_id`)  — 防重复投递

**投递前置校验**（后端强制）：
1. 候选人已登录
2. `candidate_profiles` 中 `name`、`phone`、`education` 均非空
3. `resumes` 表中存在该候选人的记录
4. 目标岗位 `status = 'active'`

---

## 6. ai_conversations（AI 对话历史表）

按 HR 账号存储每轮问答，支持刷新后恢复上下文。

| 字段名     | 类型    | 约束                  | 说明                       |
|----------|-------|----------------------|--------------------------|
| id       | BIGINT| PK, AUTO_INCREMENT   | 记录 ID                   |
| hr_id    | BIGINT| NOT NULL, FK→users.id| HR 用户 ID               |
| role     | VARCHAR(16)| NOT NULL        | 消息角色：`user` / `assistant` |
| content  | TEXT  | NOT NULL             | 消息内容                   |
| created_at| DATETIME| NOT NULL           | 记录时间                   |

**索引**：
- PRIMARY KEY (`id`)
- INDEX `idx_hr_id` (`hr_id`)

---

## 关联关系 ER 图

```
users (id)
  ├──< jobs (hr_id)                  HR 发布岗位
  ├──1 candidate_profiles (user_id)  候选人档案（1:1）
  ├──1 resumes (candidate_id)        简历元数据（1:1）
  ├──< applications (candidate_id)   投递记录
  └──< ai_conversations (hr_id)      AI 对话历史

jobs (id) >──< applications (job_id)
```

---

## 初始化 SQL（参考）

```sql
CREATE DATABASE IF NOT EXISTS recruitment DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE recruitment;
-- GORM AutoMigrate 会自动建表，无需手动执行
```
