# mushiPaper

`mushiPaper` 是一个基于 `Vue 3 + Vite + TypeScript` 与 `Go + Gin` 的壁纸网站基础工程，现已接入用户注册登录、MinIO 壁纸上传与社区公开展示链路。

## 当前能力

- 前端首页、社区页、分类页、详情页、上传页、登录注册页
- 用户注册、登录、获取当前用户
- 登录用户上传壁纸到 MinIO，并填写名称、分类、描述
- 上传后的壁纸自动进入社区公开展示
- 后端统一响应结构
- `Gin` 分层骨架：`handler / service / repository / config / router`
- MySQL 自动建表与 MinIO 上传封装
- `.env.example`、启动说明与部署骨架

## 目录结构

```text
mushiPaper/
  frontend/
  backend/
  docs/
  deploy/
  AGENTS.md
```

## 快速开始

### 1. 启动后端

```bash
cd backend
copy .env.example .env
go mod tidy
go run ./cmd/server
```

默认启动地址：`http://localhost:8080`

启动前请确保：

- MySQL 中已存在数据库 `mushipaper`
- `.env` 中已填写真实 `MINIO_ACCESS_KEY`、`MINIO_SECRET_KEY`
- `.env` 中已填写 `JWT_SECRET`

### 2. 启动前端

```bash
cd frontend
copy .env.example .env
npm install
npm run dev
```

默认启动地址：`http://localhost:5173`

## 环境变量

后端通过环境变量加载配置，不要把真实密码提交进仓库。请参考：

- [backend/.env.example](/D:/mushi/mushiPaper/backend/.env.example)

## 当前接口

- `GET /api/v1/health`
- `GET /api/v1/community/wallpapers`
- `GET /api/v1/wallpapers/:id`
- `GET /api/v1/wallpapers/:id/file`
- `GET /api/v1/categories`
- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `GET /api/v1/auth/me`
- `POST /api/v1/wallpapers/upload`

## 后续建议

1. 增加后台上传审核、删除、编辑与推荐位管理
2. 增加 Redis 缓存热门壁纸与分类统计
3. 增加更细粒度的权限控制与操作日志
4. 补充单元测试、接口测试与部署脚本

## 文档

- [docs/architecture.md](/D:/mushi/mushiPaper/docs/architecture.md)
- [deploy/docker-compose.yml](/D:/mushi/mushiPaper/deploy/docker-compose.yml)
