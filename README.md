# OneIT - IT门户网站

企业级IT门户网站，提供IT公告通知、IT服务申请和外围系统SSO登录等功能。

## 技术栈

### 后端
- Go 1.21+
- Gin Web框架
- GORM ORM
- SQLite (开发环境)

### 前端
- React 18
- TypeScript
- Vite
- Ant Design 5.x

## 项目结构

```
oneit/
├── backend/       # Go后端
├── frontend/      # React前端
├── docs/          # 文档
└── README.md
```

## 快速开始

### 后端开发

```bash
cd backend
go mod download
go run cmd/server/main.go
```

### 前端开发

```bash
cd frontend
npm install
npm run dev
```

## 文档

- [设计文档](./docs/superpowers/specs/2026-04-01-oneit-design.md)
- [实施计划](./docs/superpowers/plans/)
