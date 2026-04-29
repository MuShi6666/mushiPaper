# 架构说明

## 前端

- 技术栈：`Vue 3`、`Vite`、`TypeScript`
- 组织方式：
  - `api/` 处理请求
  - `components/` 存放通用组件
  - `views/` 存放页面
  - `router/` 管理路由
  - `utils/` 存放通用工具

## 后端

- 技术栈：`Go`、`Gin`
- 分层职责：
  - `handler`：HTTP 参数解析与返回
  - `service`：业务编排
  - `repository`：数据访问
  - `config`：环境变量和应用配置
  - `router`：路由组装

## 当前数据策略

当前后端已经切换到 `MySQL + MinIO`：

- MySQL：存储用户信息、壁纸元数据、上传者归属
- MinIO：存储用户上传的原始图片文件
- 前端社区页：展示所有公开上传的壁纸
- Redis：当前预留，后续可缓存热门列表、搜索结果、下载计数

## 当前业务链路

1. 用户在前端注册或登录
2. 前端保存 JWT，并通过 `Authorization: Bearer <token>` 访问受保护接口
3. 用户在上传页提交图片、标题、分类、描述
4. 后端把文件上传到 MinIO，把元数据写入 MySQL
5. 社区页通过后端接口读取公开壁纸列表
6. 图片展示通过后端 `/api/v1/wallpapers/:id/file` 代理读取 MinIO 对象，避免前端直接暴露高权限凭证

## 安全约束

- MinIO 凭据仅在后端使用
- 前端不直接持有高权限对象存储密钥
- 敏感配置通过 `.env` 注入
