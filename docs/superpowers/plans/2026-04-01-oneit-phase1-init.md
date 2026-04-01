# OneIT 项目实施计划 - 第一阶段：项目初始化和基础架构

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 初始化OneIT项目，创建前后端基础项目结构和配置文件

**Architecture:** 前后端分离架构，Go后端 + React前端，使用Git进行版本控制

**Tech Stack:** Go 1.21+, React 18, TypeScript, Vite, SQLite, Git

---

## 文件结构

### 后端项目文件
- `backend/go.mod` - Go模块定义
- `backend/go.sum` - Go依赖锁定
- `backend/.gitignore` - Git忽略文件
- `backend/cmd/server/main.go` - 主程序入口
- `backend/internal/api/router.go` - 路由初始化
- `backend/internal/api/health.go` - 健康检查API
- `backend/internal/config/config.go` - 配置管理
- `backend/pkg/logger/logger.go` - 日志工具

### 前端项目文件
- `frontend/package.json` - NPM依赖定义
- `frontend/package-lock.json` - NPM依赖锁定
- `frontend/tsconfig.json` - TypeScript配置
- `frontend/vite.config.ts` - Vite配置
- `frontend/.gitignore` - Git忽略文件
- `frontend/index.html` - HTML入口
- `frontend/src/main.tsx` - React入口
- `frontend/src/App.tsx` - 根组件
- `frontend/src/vite-env.d.ts` - Vite类型声明
- `frontend/src/styles/global.css` - 全局样式

### 根目录文件
- `README.md` - 项目说明
- `.gitignore` - Git忽略文件
- `docker-compose.yml` - Docker编排（可选）

---

## Task 1: 初始化Git仓库和项目目录

**Files:**
- Create: `.gitignore`
- Create: `README.md`
- Create: `backend/` (directory)
- Create: `frontend/` (directory)
- Create: `docs/` (directory)

- [ ] **Step 1: 创建根目录.gitignore**

```gitignore
# Go
backend/
*.exe
*.exe~
*.dll
*.so
*.dylib
*.test
*.out
go.work

# Node
frontend/node_modules/
frontend/dist/
frontend/.vite/

# IDE
.idea/
.vscode/
*.swp
*.swo
*~

# OS
.DS_Store
Thumbs.db

# Database
*.db
*.sqlite
*.sqlite3
```

- [ ] **Step 2: 创建README.md**

```markdown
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

- [设计文档](../docs/superpowers/specs/2026-04-01-oneit-design.md)
- [实施计划](../docs/superpowers/plans/)
```

- [ ] **Step 3: 创建项目目录结构**

```bash
mkdir -p backend/{cmd/server,internal/{api,config,models},pkg/logger}
mkdir -p frontend/{src/{components,pages,services,context,hooks,types,utils,styles,router},public}
mkdir -p docs/superpowers/{specs,plans}
```

- [ ] **Step 4: 初始化Git仓库**

```bash
git init
git add .
git commit -m "feat: initialize project structure"
```

---

## Task 2: 初始化Go后端项目

**Files:**
- Create: `backend/go.mod`
- Create: `backend/.gitignore`
- Create: `backend/cmd/server/main.go`
- Create: `backend/internal/config/config.go`
- Create: `backend/pkg/logger/logger.go`
- Create: `backend/internal/api/health.go`
- Create: `backend/internal/api/router.go`

- [ ] **Step 1: 创建backend/go.mod**

```go
module github.com/oneit/backend

go 1.21

require (
	github.com/gin-gonic/gin v1.9.1
	github.com/spf13/viper v1.18.2
	go.uber.org/zap v1.26.0
	gorm.io/driver/sqlite v1.5.4
	gorm.io/gorm v1.25.5
)
```

- [ ] **Step 2: 创建backend/.gitignore**

```gitignore
# Binaries
*.exe
*.exe~
*.dll
*.so
*.dylib
*.out

# Test binary
*.test

# Dependency directories
vendor/

# Go workspace
go.work
go.work.sum

# IDE
.idea/
.vscode/
*.swp
*.swo

# OS
.DS_Store
Thumbs.db

# Database
*.db
*.sqlite
*.sqlite3
```

- [ ] **Step 3: 创建backend/internal/config/config.go**

```go
package config

import (
	"log"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	JWT      JWTConfig
}

type ServerConfig struct {
	Port string
	Mode string
}

type DatabaseConfig struct {
	DSN string
}

type JWTConfig struct {
	Secret     string
	ExpiryHour int
}

var AppConfig *Config

func Load() {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")

	viper.SetDefault("server.port", "8080")
	viper.SetDefault("server.mode", "debug")
	viper.SetDefault("database.dsn", "oneit.db")
	viper.SetDefault("jwt.secret", "your-secret-key-change-in-production")
	viper.SetDefault("jwt.expiry_hour", 24)

	if err := viper.ReadInConfig(); err != nil {
		log.Printf("Warning: config file not found, using defaults: %v", err)
	}

	AppConfig = &Config{
		Server: ServerConfig{
			Port: viper.GetString("server.port"),
			Mode: viper.GetString("server.mode"),
		},
		Database: DatabaseConfig{
			DSN: viper.GetString("database.dsn"),
		},
		JWT: JWTConfig{
			Secret:     viper.GetString("jwt.secret"),
			ExpiryHour: viper.GetInt("jwt.expiry_hour"),
		},
	}
}
```

- [ ] **Step 4: 创建backend/pkg/logger/logger.go**

```go
package logger

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var Log *zap.Logger

func Init() {
	config := zap.NewProductionConfig()
	config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	config.OutputPaths = []string{"stdout"}
	config.ErrorOutputPaths = []string{"stderr"}

	logger, err := config.Build()
	if err != nil {
		panic(err)
	}

	Log = logger
	zap.ReplaceGlobals(logger)
}

func Sync() {
	if Log != nil {
		_ = Log.Sync()
	}
}
```

- [ ] **Step 5: 创建backend/internal/api/health.go**

```go
package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type HealthResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

func HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, HealthResponse{
		Status:  "ok",
		Message: "OneIT API is running",
	})
}
```

- [ ] **Step 6: 创建backend/internal/api/router.go**

```go
package api

import (
	"github.com/gin-gonic/gin"
)

func SetupRouter(r *gin.Engine) {
	api := r.Group("/api")
	{
		api.GET("/health", HealthCheck)
	}
}
```

- [ ] **Step 7: 创建backend/cmd/server/main.go**

```go
package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/oneit/backend/internal/api"
	"github.com/oneit/backend/internal/config"
	"github.com/oneit/backend/pkg/logger"
	"go.uber.org/zap"
)

func main() {
	logger.Init()
	defer logger.Sync()

	config.Load()

	if config.AppConfig.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()

	api.SetupRouter(r)

	addr := fmt.Sprintf(":%s", config.AppConfig.Server.Port)
	logger.Log.Info("Starting server", zap.String("addr", addr))

	if err := r.Run(addr); err != nil {
		logger.Log.Fatal("Failed to start server", zap.Error(err))
	}
}
```

- [ ] **Step 8: 初始化Go模块和下载依赖**

```bash
cd backend
go mod tidy
```

- [ ] **Step 9: 测试后端编译**

```bash
go build -o bin/server ./cmd/server
./bin/server
# 按Ctrl+C停止
# 预期：看到 "Starting server" 日志
```

- [ ] **Step 10: 提交代码**

```bash
git add backend/
git commit -m "feat: initialize Go backend project structure"
```

---

## Task 3: 初始化React前端项目

**Files:**
- Create: `frontend/package.json`
- Create: `frontend/package-lock.json` (通过npm install生成)
- Create: `frontend/tsconfig.json`
- Create: `frontend/vite.config.ts`
- Create: `frontend/.gitignore`
- Create: `frontend/index.html`
- Create: `frontend/src/main.tsx`
- Create: `frontend/src/App.tsx`
- Create: `frontend/src/vite-env.d.ts`
- Create: `frontend/src/styles/global.css`

- [ ] **Step 1: 创建frontend/package.json**

```json
{
  "name": "oneit-frontend",
  "version": "1.0.0",
  "type": "module",
  "scripts": {
    "dev": "vite",
    "build": "tsc && vite build",
    "preview": "vite preview",
    "lint": "eslint . --ext ts,tsx --report-unused-disable-directives --max-warnings 0",
    "format": "prettier --write \"src/**/*.{ts,tsx,css,json}\""
  },
  "dependencies": {
    "react": "^18.2.0",
    "react-dom": "^18.2.0",
    "react-router-dom": "^6.20.0",
    "antd": "^5.12.0",
    "@ant-design/icons": "^5.2.0",
    "axios": "^1.6.0",
    "dayjs": "^1.11.0"
  },
  "devDependencies": {
    "@types/react": "^18.2.43",
    "@types/react-dom": "^18.2.17",
    "@typescript-eslint/eslint-plugin": "^6.14.0",
    "@typescript-eslint/parser": "^6.14.0",
    "@vitejs/plugin-react": "^4.2.1",
    "eslint": "^8.55.0",
    "eslint-plugin-react-hooks": "^4.6.0",
    "eslint-plugin-react-refresh": "^0.4.5",
    "prettier": "^3.1.0",
    "typescript": "^5.3.3",
    "vite": "^5.0.8"
  }
}
```

- [ ] **Step 2: 创建frontend/.gitignore**

```gitignore
# Dependencies
node_modules/
.pnp
.pnp.js

# Build outputs
dist/
dist-ssr/
*.local

# IDE
.idea/
.vscode/
*.swp
*.swo
*~

# OS
.DS_Store
Thumbs.db

# Environment
.env
.env.local
.env.*.local

# Logs
npm-debug.log*
yarn-debug.log*
yarn-error.log*
pnpm-debug.log*
lerna-debug.log*
```

- [ ] **Step 3: 创建frontend/tsconfig.json**

```json
{
  "compilerOptions": {
    "target": "ES2020",
    "useDefineForClassFields": true,
    "lib": ["ES2020", "DOM", "DOM.Iterable"],
    "module": "ESNext",
    "skipLibCheck": true,
    "moduleResolution": "bundler",
    "allowImportingTsExtensions": true,
    "resolveJsonModule": true,
    "isolatedModules": true,
    "noEmit": true,
    "jsx": "react-jsx",
    "strict": true,
    "noUnusedLocals": true,
    "noUnusedParameters": true,
    "noFallthroughCasesInSwitch": true,
    "baseUrl": ".",
    "paths": {
      "@/*": ["src/*"]
    }
  },
  "include": ["src"],
  "references": [{ "path": "./tsconfig.node.json" }]
}
```

- [ ] **Step 4: 创建frontend/tsconfig.node.json**

```json
{
  "compilerOptions": {
    "composite": true,
    "skipLibCheck": true,
    "module": "ESNext",
    "moduleResolution": "bundler",
    "allowSyntheticDefaultImports": true
  },
  "include": ["vite.config.ts"]
}
```

- [ ] **Step 5: 创建frontend/vite.config.ts**

```typescript
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import path from 'path'

export default defineConfig({
  plugins: [react()],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src'),
    },
  },
  server: {
    port: 3000,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
    },
  },
})
```

- [ ] **Step 6: 创建frontend/index.html**

```html
<!doctype html>
<html lang="zh-CN">
  <head>
    <meta charset="UTF-8" />
    <link rel="icon" type="image/svg+xml" href="/vite.svg" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>OneIT - IT门户网站</title>
  </head>
  <body>
    <div id="root"></div>
    <script type="module" src="/src/main.tsx"></script>
  </body>
</html>
```

- [ ] **Step 7: 创建frontend/src/vite-env.d.ts**

```typescript
/// <reference types="vite/client" />
```

- [ ] **Step 8: 创建frontend/src/styles/global.css**

```css
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

body {
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial,
    'Noto Sans', sans-serif;
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
}

#root {
  min-height: 100vh;
}
```

- [ ] **Step 9: 创建frontend/src/App.tsx**

```typescript
import { ConfigProvider } from 'antd'
import zhCN from 'antd/locale/zh_CN'
import { BrowserRouter } from 'react-router-dom'
import './styles/global.css'

function App() {
  return (
    <ConfigProvider locale={zhCN}>
      <BrowserRouter>
        <div style={{ padding: '20px', textAlign: 'center' }}>
          <h1>OneIT - IT门户网站</h1>
          <p>项目初始化成功！</p>
        </div>
      </BrowserRouter>
    </ConfigProvider>
  )
}

export default App
```

- [ ] **Step 10: 创建frontend/src/main.tsx**

```typescript
import React from 'react'
import ReactDOM from 'react-dom/client'
import App from './App.tsx'

ReactDOM.createRoot(document.getElementById('root')!).render(
  <React.StrictMode>
    <App />
  </React.StrictMode>,
)
```

- [ ] **Step 11: 安装前端依赖**

```bash
cd frontend
npm install
```

- [ ] **Step 12: 测试前端开发服务器**

```bash
npm run dev
# 按Ctrl+C停止
# 预期：看到 "Local: http://localhost:3000/"
```

- [ ] **Step 13: 提交代码**

```bash
git add frontend/
git commit -m "feat: initialize React frontend project structure"
```

---

## Task 4: 创建配置文件示例

**Files:**
- Create: `backend/config/config.yaml.example`

- [ ] **Step 1: 创建backend/config/config.yaml.example**

```yaml
server:
  port: "8080"
  mode: "debug"

database:
  dsn: "oneit.db"

jwt:
  secret: "change-this-secret-in-production"
  expiry_hour: 24
```

- [ ] **Step 2: 复制为实际配置文件**

```bash
cd backend
cp config/config.yaml.example config/config.yaml
```

- [ ] **Step 3: 更新backend/.gitignore以排除实际配置文件**

在 `backend/.gitignore` 末尾添加：

```
config/config.yaml
.env
```

- [ ] **Step 4: 提交代码**

```bash
git add backend/config/config.yaml.example backend/.gitignore
git commit -m "feat: add config file example"
```

---

## 第一阶段完成检查

- [ ] Git仓库已初始化
- [ ] 项目目录结构已创建
- [ ] Go后端项目已初始化并可编译
- [ ] React前端项目已初始化并可启动
- [ ] 配置文件示例已创建
- [ ] 所有任务都已提交

---

## 下一步

第一阶段完成后，请继续实施：
- **第二阶段**: 数据库和模型
- **第三阶段**: 用户认证和SSO
- **第四阶段**: 公告通知模块
- **第五阶段**: 服务申请模块
- **第六阶段**: 前端页面开发

