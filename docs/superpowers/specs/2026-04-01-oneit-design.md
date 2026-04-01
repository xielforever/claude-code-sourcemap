# OneIT 项目设计文档

**日期**: 2026-04-01
**项目名称**: OneIT - IT门户网站
**版本**: v1.0

***

## 1. 项目概述

### 1.1 项目目标

OneIT是一个企业级IT门户网站，提供IT公告通知、IT服务申请和外围系统SSO登录等核心功能。

### 1.2 核心功能

- **用户认证与SSO登录**: 支持OAuth 2.0、SAML 2.0、LDAP多种SSO协议
- **IT公告与通知**: 公告发布、浏览、搜索
- **IT服务申请**: 服务表单、审批流程、状态跟踪
- **权限管理**: 基于角色的访问控制（RBAC）

***

## 2. 产品架构

### 2.1 产品功能架构

```mermaid
graph TB
    subgraph 用户层[用户访问层]
        A[Web浏览器]
        B[移动设备]
    end
    
    subgraph 展示层[前端展示层]
        C[React 应用]
        D[Ant Design 组件]
        E[页面路由]
    end
    
    subgraph 业务层[业务功能层]
        F[认证模块]
        G[公告模块]
        H[服务申请模块]
        I[权限管理模块]
    end
    
    subgraph 支撑层[技术支撑层]
        J[SSO集成]
        K[API网关]
        L[缓存服务]
        M[日志服务]
    end
    
    subgraph 数据层[数据持久层]
        N[(用户数据)]
        O[(公告数据)]
        P[(申请数据)]
        Q[(权限数据)]
    end
    
    A --> C
    B --> C
    C --> D
    C --> E
    D --> F
    D --> G
    D --> H
    D --> I
    E --> F
    E --> G
    E --> H
    E --> I
    F --> J
    G --> K
    H --> K
    I --> K
    F --> L
    G --> L
    H --> L
    I --> L
    F --> M
    G --> M
    H --> M
    I --> M
    J --> N
    K --> N
    K --> O
    K --> P
    K --> Q
    
    style A fill:#e1f5ff
    style B fill:#e1f5ff
    style C fill:#c8e6c9
    style D fill:#c8e6c9
    style E fill:#c8e6c9
    style F fill:#fff3e0
    style G fill:#fff3e0
    style H fill:#fff3e0
    style I fill:#fff3e0
    style J fill:#f3e5f5
    style K fill:#f3e5f5
    style L fill:#f3e5f5
    style M fill:#f3e5f5
```

***

## 3. 技术架构

### 3.1 技术架构图

```mermaid
graph LR
    subgraph 前端层[前端]
        direction TB
        A[React 18]
        B[Ant Design 5.x]
        C[TypeScript]
        D[Vite]
        E[React Router v6]
        F[Axios]
        A --> B
        A --> C
        A --> D
        A --> E
        A --> F
    end
    
    subgraph 网关层[API网关]
        G[Gin Web框架]
        H[CORS中间件]
        I[认证中间件]
        J[日志中间件]
        G --> H
        G --> I
        G --> J
    end
    
    subgraph 业务逻辑层[后端服务]
        K[认证服务]
        L[公告服务]
        M[服务申请服务]
        N[权限服务]
    end
    
    subgraph SSO集成层[SSO集成]
        O[OAuth 2.0]
        P[SAML 2.0]
        Q[LDAP]
    end
    
    subgraph 数据层[数据存储]
        R[(SQLite)]
    end
    
    F -- HTTP/JSON --> G
    G --> K
    G --> L
    G --> M
    G --> N
    K --> O
    K --> P
    K --> Q
    K --> R
    L --> R
    M --> R
    N --> R
    
    style 前端层 fill:#e3f2fd
    style 网关层 fill:#fff3e0
    style 业务逻辑层 fill:#e8f5e9
    style SSO集成层 fill:#f3e5f5
    style 数据层 fill:#ffebee
```

### 3.2 技术栈详情

#### 前端技术栈

| 类别            | 技术选型                           | 版本      | 说明                 |
| ------------- | ------------------------------ | ------- | ------------------ |
| **核心框架**      | React                          | ^18.2.0 | 使用Hooks和函数组件       |
| **UI组件库**     | Ant Design                     | ^5.12.0 | 企业级UI组件库           |
| **样式方案**      | Ant Design Style + CSS Modules | -       | 组件库样式 + 模块化CSS     |
| **构建工具**      | Vite                           | ^5.0.0  | 新一代前端构建工具，快速冷启动    |
| **开发语言**      | TypeScript                     | ^5.3.0  | 类型安全，提升代码质量        |
| **路由管理**      | React Router DOM               | ^6.20.0 | 声明式路由，支持懒加载        |
| **状态管理**      | React Context API + Hooks      | -       | 轻量级状态管理，避免过度工程化    |
| **HTTP客户端**   | Axios                          | ^1.6.0  | 支持拦截器、请求取消等        |
| **表单处理**      | Ant Design Form                | -       | 内置表单验证和数据绑定        |
| **图标库**       | @ant-design/icons              | ^5.2.0  | Ant Design官方图标库    |
| **日期处理**      | dayjs                          | ^1.11.0 | 轻量级日期库，替代Moment.js |
| **工具库**       | lodash-es                      | ^4.17.0 | 函数式工具库（ES模块版本）     |
| **代码规范**      | ESLint + Prettier              | -       | 代码质量检查和格式化         |
| **Git hooks** | Husky + lint-staged            | -       | 提交前代码检查            |

**前端package.json依赖示例**:

```json
{
  "dependencies": {
    "react": "^18.2.0",
    "react-dom": "^18.2.0",
    "antd": "^5.12.0",
    "@ant-design/icons": "^5.2.0",
    "react-router-dom": "^6.20.0",
    "axios": "^1.6.0",
    "dayjs": "^1.11.0",
    "lodash-es": "^4.17.0"
  },
  "devDependencies": {
    "@types/react": "^18.2.0",
    "@types/react-dom": "^18.2.0",
    "@types/lodash-es": "^4.17.0",
    "@vitejs/plugin-react": "^4.2.0",
    "typescript": "^5.3.0",
    "vite": "^5.0.0",
    "eslint": "^8.55.0",
    "prettier": "^3.1.0",
    "husky": "^8.0.0",
    "lint-staged": "^15.2.0"
  }
}
```

#### 后端技术栈

| 类别            | 技术选型        | 版本/包名                                           | 说明              |
| ------------- | ----------- | ----------------------------------------------- | --------------- |
| **开发语言**      | Go          | 1.21+                                           | 静态类型，高性能，并发友好   |
| **Web框架**     | Gin         | github.com/gin-gonic/gin v1.9.0                 | 高性能HTTP框架，API友好 |
| **数据库驱动**     | SQLite      | github.com/mattn/go-sqlite3 v1.14.0             | SQLite驱动（开发环境）  |
| **ORM**       | GORM        | gorm.io/gorm v1.25.0                            | 功能丰富的Go ORM库    |
| **JWT认证**     | JWT         | github.com/golang-jwt/jwt/v5 v5.2.0             | JWT Token生成和验证  |
| **配置管理**      | Viper       | github.com/spf13/viper v1.17.0                  | 多格式配置文件管理       |
| **日志库**       | Zap         | go.uber.org/zap v1.26.0                         | 高性能结构化日志        |
| **请求校验**      | Validator   | github.com/go-playground/validator/v10 v10.16.0 | 结构体参数校验         |
| **CORS处理**    | CORS        | github.com/gin-contrib/cors v1.5.0              | 跨域请求处理          |
| **限流中间件**     | Rate Limit  | github.com/gin-contrib/ratelimit v0.3.0         | API请求限流         |
| **OAuth 2.0** | OAuth2      | golang.org/x/oauth2 v0.15.0                     | OAuth 2.0协议支持   |
| **SAML 2.0**  | SAML        | github.com/russellhaering/gosaml2 v1.15.0       | SAML 2.0协议支持    |
| **LDAP**      | LDAP        | github.com/go-ldap/ldap/v3 v3.2.4               | LDAP协议支持        |
| **UUID生成**    | Google UUID | github.com/google/uuid v1.5.0                   | UUID生成          |
| **工具库**       | Go Kit      | -                                               | 工具函数集合          |

**后端go.mod示例**:

```go
module github.com/oneit/backend

go 1.21

require (
    github.com/gin-gonic/gin v1.9.0
    github.com/mattn/go-sqlite3 v1.14.18
    gorm.io/gorm v1.25.5
    gorm.io/driver/sqlite v1.5.4
    github.com/golang-jwt/jwt/v5 v5.2.0
    github.com/spf13/viper v1.17.0
    go.uber.org/zap v1.26.0
    github.com/go-playground/validator/v10 v10.16.0
    github.com/gin-contrib/cors v1.5.0
    github.com/gin-contrib/ratelimit v0.3.0
    golang.org/x/oauth2 v0.15.0
    github.com/russellhaering/gosaml2 v1.15.0
    github.com/go-ldap/ldap/v3 v3.2.4
    github.com/google/uuid v1.5.0
)
```

#### 开发工具

| 工具类型        | 推荐工具                  | 说明                   |
| ----------- | --------------------- | -------------------- |
| **IDE/编辑器** | VS Code / GoLand      | VS Code轻量，GoLand功能强大 |
| **API测试**   | Postman / curl        | API接口测试              |
| **数据库工具**   | DB Browser for SQLite | SQLite数据库可视化管理       |
| **版本控制**    | Git                   | 代码版本管理               |
| **API文档**   | Swagger / OpenAPI     | 自动生成API文档（可选）        |

#### 浏览器支持

- Chrome/Edge (最新版)
- Firefox (最新版)
- Safari (最新版)
- 不支持IE11及以下版本

### 3.3 目录结构

```
oneit/
├── frontend/                    # React前端
│   ├── src/
│   │   ├── components/         # 通用组件
│   │   ├── pages/             # 页面组件
│   │   ├── services/          # API服务
│   │   ├── context/           # React Context
│   │   ├── types/             # TypeScript类型定义
│   │   └── utils/             # 工具函数
│   ├── public/
│   ├── package.json
│   └── vite.config.ts
├── backend/                    # Go后端
│   ├── cmd/
│   │   └── server/            # 主程序入口
│   ├── internal/
│   │   ├── api/               # API处理层
│   │   ├── models/            # 数据模型
│   │   ├── repository/        # 数据访问层
│   │   ├── service/           # 业务逻辑层
│   │   ├── auth/              # 认证模块
│   │   │   ├── oauth2/        # OAuth 2.0
│   │   │   ├── saml/          # SAML 2.0
│   │   │   └── ldap/          # LDAP
│   │   └── middleware/        # 中间件
│   ├── config/                # 配置文件
│   ├── go.mod
│   └── go.sum
└── docs/                       # 文档
    └── superpowers/
        └── specs/
            └── 2026-04-01-oneit-design.md
```

***

## 4. 数据库设计

### 4.1 ER图（实体关系图）

```mermaid
erDiagram
    USERS ||--o{ ANNOUNCEMENTS : publishes
    USERS ||--o{ SERVICE_REQUESTS : submits
    USERS ||--o{ SERVICE_REQUESTS : approves
    USERS }|--|| ROLES : has
    USERS ||--o{ ANNOUNCEMENT_READS : reads
    USERS ||--o{ USER_SSO_MAPPINGS : has
    ANNOUNCEMENTS ||--o{ ANNOUNCEMENT_READS : is_read_by
    SERVICE_REQUESTS ||--o{ REQUEST_COMMENTS : has
    USERS ||--o{ REQUEST_COMMENTS : writes
    ROLES ||--o{ ROLE_PERMISSIONS : has
    PERMISSIONS ||--o{ ROLE_PERMISSIONS : assigned_to
    USER_SSO_MAPPINGS }o--|| SSO_CONFIGS : uses

    USERS {
        int id PK
        string username UK
        string email UK
        string name
        int role_id FK
        string department
        string phone
        boolean is_active
        datetime last_login_at
        datetime created_at
        datetime updated_at
    }

    ROLES {
        int id PK
        string name UK
        string description
        datetime created_at
        datetime updated_at
    }

    PERMISSIONS {
        int id PK
        string name UK
        string code UK
        string description
        string module
        datetime created_at
    }

    ROLE_PERMISSIONS {
        int id PK
        int role_id FK
        int permission_id FK
    }

    USER_SSO_MAPPINGS {
        int id PK
        int user_id FK
        int sso_config_id FK
        string provider_type
        string sso_uid
        text profile_data
        datetime last_used_at
        datetime created_at
        datetime updated_at
    }

    SSO_CONFIGS {
        int id PK
        string provider_name
        string provider_type
        text config
        boolean is_enabled
        int sort_order
        datetime created_at
        datetime updated_at
    }

    ANNOUNCEMENTS {
        int id PK
        string title
        text content
        int author_id FK
        string priority
        boolean is_published
        datetime published_at
        datetime valid_from
        datetime valid_until
        int view_count
        datetime created_at
        datetime updated_at
    }

    ANNOUNCEMENT_READS {
        int id PK
        int announcement_id FK
        int user_id FK
        datetime read_at
    }

    SERVICE_REQUESTS {
        int id PK
        string request_number UK
        string request_type
        string title
        text description
        text form_data
        int requester_id FK
        string status
        int approver_id FK
        datetime approved_at
        text rejection_reason
        datetime closed_at
        datetime created_at
        datetime updated_at
    }

    REQUEST_COMMENTS {
        int id PK
        int request_id FK
        int user_id FK
        text content
        datetime created_at
    }
```

### 4.2 核心数据表详解

#### users (用户表)

存储用户基本信息和SSO关联信息。

| 字段              | 类型           | 约束                         | 说明                          |
| --------------- | ------------ | -------------------------- | --------------------------- |
| id              | INTEGER      | PRIMARY KEY AUTOINCREMENT  | 用户ID                        |
| username        | VARCHAR(100) | UNIQUE NOT NULL            | 用户名                         |
| email           | VARCHAR(255) | UNIQUE NOT NULL            | 邮箱                          |
| name            | VARCHAR(100) | <br />                     | 真实姓名                        |
| sso\_provider   | VARCHAR(50)  | <br />                     | SSO提供商类型 (oauth2/saml/ldap) |
| sso\_id         | VARCHAR(255) | <br />                     | SSO唯一标识                     |
| role\_id        | INTEGER      | REFERENCES roles(id)       | 角色ID                        |
| department      | VARCHAR(100) | <br />                     | 部门                          |
| phone           | VARCHAR(20)  | <br />                     | 电话                          |
| is\_active      | BOOLEAN      | DEFAULT TRUE               | 是否激活                        |
| last\_login\_at | DATETIME     | <br />                     | 最后登录时间                      |
| created\_at     | DATETIME     | DEFAULT CURRENT\_TIMESTAMP | 创建时间                        |
| updated\_at     | DATETIME     | DEFAULT CURRENT\_TIMESTAMP | 更新时间                        |

```sql
CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username VARCHAR(100) UNIQUE NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    name VARCHAR(100),
    sso_provider VARCHAR(50),
    sso_id VARCHAR(255),
    role_id INTEGER REFERENCES roles(id),
    department VARCHAR(100),
    phone VARCHAR(20),
    is_active BOOLEAN DEFAULT TRUE,
    last_login_at DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_users_sso ON users(sso_provider, sso_id);
CREATE INDEX idx_users_role ON users(role_id);
CREATE INDEX idx_users_email ON users(email);
```

#### roles (角色表)

定义系统角色。

| 字段          | 类型          | 约束                         | 说明   |
| ----------- | ----------- | -------------------------- | ---- |
| id          | INTEGER     | PRIMARY KEY AUTOINCREMENT  | 角色ID |
| name        | VARCHAR(50) | UNIQUE NOT NULL            | 角色名称 |
| description | TEXT        | <br />                     | 角色描述 |
| created\_at | DATETIME    | DEFAULT CURRENT\_TIMESTAMP | 创建时间 |
| updated\_at | DATETIME    | DEFAULT CURRENT\_TIMESTAMP | 更新时间 |

```sql
CREATE TABLE roles (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name VARCHAR(50) UNIQUE NOT NULL,
    description TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

#### permissions (权限表)

定义系统权限项。

| 字段          | 类型           | 约束                         | 说明   |
| ----------- | ------------ | -------------------------- | ---- |
| id          | INTEGER      | PRIMARY KEY AUTOINCREMENT  | 权限ID |
| name        | VARCHAR(100) | UNIQUE NOT NULL            | 权限名称 |
| code        | VARCHAR(100) | UNIQUE NOT NULL            | 权限代码 |
| description | TEXT         | <br />                     | 权限描述 |
| module      | VARCHAR(50)  | <br />                     | 所属模块 |
| created\_at | DATETIME     | DEFAULT CURRENT\_TIMESTAMP | 创建时间 |

```sql
CREATE TABLE permissions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name VARCHAR(100) UNIQUE NOT NULL,
    code VARCHAR(100) UNIQUE NOT NULL,
    description TEXT,
    module VARCHAR(50),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

#### role\_permissions (角色权限关联表)

多对多关联表，角色与权限的关系。

| 字段             | 类型      | 约束                                  | 说明   |
| -------------- | ------- | ----------------------------------- | ---- |
| id             | INTEGER | PRIMARY KEY AUTOINCREMENT           | 主键   |
| role\_id       | INTEGER | NOT NULL REFERENCES roles(id)       | 角色ID |
| permission\_id | INTEGER | NOT NULL REFERENCES permissions(id) | 权限ID |

```sql
CREATE TABLE role_permissions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    role_id INTEGER NOT NULL REFERENCES roles(id),
    permission_id INTEGER NOT NULL REFERENCES permissions(id),
    UNIQUE(role_id, permission_id)
);

CREATE INDEX idx_role_permissions_role ON role_permissions(role_id);
CREATE INDEX idx_role_permissions_permission ON role_permissions(permission_id);
```

#### announcements (公告表)

存储IT公告信息。

| 字段            | 类型           | 约束                         | 说明                           |
| ------------- | ------------ | -------------------------- | ---------------------------- |
| id            | INTEGER      | PRIMARY KEY AUTOINCREMENT  | 公告ID                         |
| title         | VARCHAR(200) | NOT NULL                   | 公告标题                         |
| content       | TEXT         | NOT NULL                   | 公告内容                         |
| author\_id    | INTEGER      | REFERENCES users(id)       | 作者ID                         |
| priority      | VARCHAR(20)  | DEFAULT 'normal'           | 优先级 (low/normal/high/urgent) |
| is\_published | BOOLEAN      | DEFAULT FALSE              | 是否发布                         |
| published\_at | DATETIME     | <br />                     | 发布时间                         |
| valid\_from   | DATETIME     | <br />                     | 有效期开始                        |
| valid\_until  | DATETIME     | <br />                     | 有效期结束                        |
| view\_count   | INTEGER      | DEFAULT 0                  | 浏览次数                         |
| created\_at   | DATETIME     | DEFAULT CURRENT\_TIMESTAMP | 创建时间                         |
| updated\_at   | DATETIME     | DEFAULT CURRENT\_TIMESTAMP | 更新时间                         |

```sql
CREATE TABLE announcements (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title VARCHAR(200) NOT NULL,
    content TEXT NOT NULL,
    author_id INTEGER REFERENCES users(id),
    priority VARCHAR(20) DEFAULT 'normal',
    is_published BOOLEAN DEFAULT FALSE,
    published_at DATETIME,
    valid_from DATETIME,
    valid_until DATETIME,
    view_count INTEGER DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_announcements_published ON announcements(is_published, published_at);
CREATE INDEX idx_announcements_priority ON announcements(priority);
CREATE INDEX idx_announcements_author ON announcements(author_id);
```

#### announcement\_reads (公告阅读记录表)

记录用户对公告的阅读情况。

| 字段               | 类型       | 约束                                    | 说明   |
| ---------------- | -------- | ------------------------------------- | ---- |
| id               | INTEGER  | PRIMARY KEY AUTOINCREMENT             | 主键   |
| announcement\_id | INTEGER  | NOT NULL REFERENCES announcements(id) | 公告ID |
| user\_id         | INTEGER  | NOT NULL REFERENCES users(id)         | 用户ID |
| read\_at         | DATETIME | DEFAULT CURRENT\_TIMESTAMP            | 阅读时间 |

```sql
CREATE TABLE announcement_reads (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    announcement_id INTEGER NOT NULL REFERENCES announcements(id),
    user_id INTEGER NOT NULL REFERENCES users(id),
    read_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(announcement_id, user_id)
);

CREATE INDEX idx_announcement_reads_user ON announcement_reads(user_id);
CREATE INDEX idx_announcement_reads_announcement ON announcement_reads(announcement_id);
```

#### service\_requests (服务申请表)

存储IT服务申请信息。

| 字段                | 类型           | 约束                            | 说明                                              |
| ----------------- | ------------ | ----------------------------- | ----------------------------------------------- |
| id                | INTEGER      | PRIMARY KEY AUTOINCREMENT     | 申请ID                                            |
| request\_number   | VARCHAR(50)  | UNIQUE NOT NULL               | 申请编号                                            |
| request\_type     | VARCHAR(100) | NOT NULL                      | 申请类型                                            |
| title             | VARCHAR(200) | NOT NULL                      | 申请标题                                            |
| description       | TEXT         | <br />                        | 申请描述                                            |
| form\_data        | TEXT         | <br />                        | 表单数据(JSON)                                      |
| requester\_id     | INTEGER      | NOT NULL REFERENCES users(id) | 申请人ID                                           |
| status            | VARCHAR(50)  | DEFAULT 'pending'             | 状态 (pending/approving/approved/rejected/closed) |
| approver\_id      | INTEGER      | REFERENCES users(id)          | 审批人ID                                           |
| approved\_at      | DATETIME     | <br />                        | 审批时间                                            |
| rejection\_reason | TEXT         | <br />                        | 拒绝原因                                            |
| closed\_at        | DATETIME     | <br />                        | 关闭时间                                            |
| created\_at       | DATETIME     | DEFAULT CURRENT\_TIMESTAMP    | 创建时间                                            |
| updated\_at       | DATETIME     | DEFAULT CURRENT\_TIMESTAMP    | 更新时间                                            |

```sql
CREATE TABLE service_requests (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    request_number VARCHAR(50) UNIQUE NOT NULL,
    request_type VARCHAR(100) NOT NULL,
    title VARCHAR(200) NOT NULL,
    description TEXT,
    form_data TEXT,
    requester_id INTEGER NOT NULL REFERENCES users(id),
    status VARCHAR(50) DEFAULT 'pending',
    approver_id INTEGER REFERENCES users(id),
    approved_at DATETIME,
    rejection_reason TEXT,
    closed_at DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_service_requests_requester ON service_requests(requester_id);
CREATE INDEX idx_service_requests_status ON service_requests(status);
CREATE INDEX idx_service_requests_type ON service_requests(request_type);
CREATE INDEX idx_service_requests_created ON service_requests(created_at);
```

#### request\_comments (申请评论表)

存储服务申请的评论和沟通记录。

| 字段          | 类型       | 约束                                        | 说明    |
| ----------- | -------- | ----------------------------------------- | ----- |
| id          | INTEGER  | PRIMARY KEY AUTOINCREMENT                 | 评论ID  |
| request\_id | INTEGER  | NOT NULL REFERENCES service\_requests(id) | 申请ID  |
| user\_id    | INTEGER  | NOT NULL REFERENCES users(id)             | 发表人ID |
| content     | TEXT     | NOT NULL                                  | 评论内容  |
| created\_at | DATETIME | DEFAULT CURRENT\_TIMESTAMP                | 创建时间  |

```sql
CREATE TABLE request_comments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    request_id INTEGER NOT NULL REFERENCES service_requests(id),
    user_id INTEGER NOT NULL REFERENCES users(id),
    content TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_request_comments_request ON request_comments(request_id);
CREATE INDEX idx_request_comments_user ON request_comments(user_id);
```

#### sso\_configs (SSO配置表)

存储各SSO提供商的配置信息。

| 字段             | 类型           | 约束                         | 说明                       |
| -------------- | ------------ | -------------------------- | ------------------------ |
| id             | INTEGER      | PRIMARY KEY AUTOINCREMENT  | 配置ID                     |
| provider\_name | VARCHAR(100) | NOT NULL                   | 提供商名称                    |
| provider\_type | VARCHAR(50)  | NOT NULL                   | 提供商类型 (oauth2/saml/ldap) |
| config         | TEXT         | <br />                     | 配置详情(JSON)               |
| is\_enabled    | BOOLEAN      | DEFAULT TRUE               | 是否启用                     |
| sort\_order    | INTEGER      | DEFAULT 0                  | 排序                       |
| created\_at    | DATETIME     | DEFAULT CURRENT\_TIMESTAMP | 创建时间                     |
| updated\_at    | DATETIME     | DEFAULT CURRENT\_TIMESTAMP | 更新时间                     |

```sql
CREATE TABLE sso_configs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    provider_name VARCHAR(100) NOT NULL,
    provider_type VARCHAR(50) NOT NULL,
    config TEXT,
    is_enabled BOOLEAN DEFAULT TRUE,
    sort_order INTEGER DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_sso_configs_enabled ON sso_configs(is_enabled);
CREATE INDEX idx_sso_configs_type ON sso_configs(provider_type);
```

### 4.3 初始化数据

#### 初始化角色数据

```sql
INSERT INTO roles (name, description) VALUES
('admin', '系统管理员，拥有所有权限'),
('approver', '审批者，可审批服务申请'),
('user', '普通用户，基本功能权限');
```

#### 初始化权限数据

```sql
INSERT INTO permissions (name, code, description, module) VALUES
('查看公告', 'announcement:view', '查看公告列表和详情', 'announcement'),
('发布公告', 'announcement:create', '创建和发布公告', 'announcement'),
('编辑公告', 'announcement:edit', '编辑公告', 'announcement'),
('删除公告', 'announcement:delete', '删除公告', 'announcement'),
('提交申请', 'request:create', '提交服务申请', 'request'),
('查看申请', 'request:view', '查看自己的申请', 'request'),
('审批申请', 'request:approve', '审批服务申请', 'request'),
('管理用户', 'user:manage', '管理用户账号', 'user'),
('配置SSO', 'sso:manage', '配置SSO集成', 'sso');
```

#### 为管理员角色分配所有权限

```sql
INSERT INTO role_permissions (role_id, permission_id)
SELECT 1, id FROM permissions;
```

#### 为审批者角色分配权限

```sql
INSERT INTO role_permissions (role_id, permission_id)
SELECT 2, id FROM permissions WHERE code IN (
    'announcement:view',
    'request:view',
    'request:approve'
);
```

#### 为普通用户角色分配权限

```sql
INSERT INTO role_permissions (role_id, permission_id)
SELECT 3, id FROM permissions WHERE code IN (
    'announcement:view',
    'request:create',
    'request:view'
);
```

***

## 5. 用户与SSO系统映射关系

### 5.1 映射关系设计

为了支持用户通过多个SSO提供商登录，我们采用**用户表 + SSO关联表**的设计模式。

```mermaid
erDiagram
    USERS ||--o{ USER_SSO_MAPPINGS : "关联"
    USER_SSO_MAPPINGS }o--|| SSO_CONFIGS : "使用"

    USERS {
        int id PK
        string username UK
        string email UK
        string name
        int role_id FK
    }

    USER_SSO_MAPPINGS {
        int id PK
        int user_id FK
        int sso_config_id FK
        string provider_type
        string sso_uid
        json profile_data
        datetime last_used_at
    }

    SSO_CONFIGS {
        int id PK
        string provider_name
        string provider_type
        json config
    }
```

### 5.2 user\_sso\_mappings (用户SSO关联表)

新增表，用于存储用户与SSO提供商的多对多关联关系。

| 字段              | 类型           | 约束                                   | 说明                       |
| --------------- | ------------ | ------------------------------------ | ------------------------ |
| id              | INTEGER      | PRIMARY KEY AUTOINCREMENT            | 主键ID                     |
| user\_id        | INTEGER      | NOT NULL REFERENCES users(id)        | 本地用户ID                   |
| sso\_config\_id | INTEGER      | NOT NULL REFERENCES sso\_configs(id) | SSO配置ID                  |
| provider\_type  | VARCHAR(50)  | NOT NULL                             | 提供商类型 (oauth2/saml/ldap) |
| sso\_uid        | VARCHAR(255) | NOT NULL                             | SSO侧唯一用户ID               |
| profile\_data   | TEXT         | <br />                               | SSO返回的用户信息(JSON)         |
| last\_used\_at  | DATETIME     | <br />                               | 最后使用此SSO登录的时间            |
| created\_at     | DATETIME     | DEFAULT CURRENT\_TIMESTAMP           | 创建时间                     |
| updated\_at     | DATETIME     | DEFAULT CURRENT\_TIMESTAMP           | 更新时间                     |

```sql
CREATE TABLE user_sso_mappings (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users(id),
    sso_config_id INTEGER NOT NULL REFERENCES sso_configs(id),
    provider_type VARCHAR(50) NOT NULL,
    sso_uid VARCHAR(255) NOT NULL,
    profile_data TEXT,
    last_used_at DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(sso_config_id, sso_uid)
);

CREATE INDEX idx_user_sso_user ON user_sso_mappings(user_id);
CREATE INDEX idx_user_sso_provider ON user_sso_mappings(sso_config_id, sso_uid);
CREATE INDEX idx_user_sso_type ON user_sso_mappings(provider_type);
```

### 5.3 映射策略

#### 5.3.1 字段映射规则

从SSO提供商获取的用户信息映射到本地用户表：

| SSO字段                         | 本地字段       | 说明        |
| ----------------------------- | ---------- | --------- |
| sub/name\_id/uid              | sso\_uid   | SSO唯一标识   |
| email                         | email      | 邮箱（唯一索引）  |
| preferred\_username/username  | username   | 用户名（唯一索引） |
| name/given\_name+family\_name | name       | 真实姓名      |
| department                    | department | 部门        |
| phone\_number                 | phone      | 电话        |

#### 5.3.2 用户匹配优先级

SSO登录时，按以下顺序匹配本地用户：

1. **精确匹配**：通过 `(sso_config_id, sso_uid)` 在 `user_sso_mappings` 表中查找
2. **邮箱匹配**：如果未找到，通过SSO返回的email在 `users` 表中查找
3. **自动创建**：如果都未找到，自动创建新用户

### 5.4 认证流程图

```mermaid
sequenceDiagram
    participant User as 用户
    participant Frontend as 前端
    participant Backend as 后端API
    participant SSO as SSO提供商
    participant DB as 数据库

    User->>Frontend: 点击SSO登录
    Frontend->>Backend: 请求SSO授权URL
    Backend->>SSO: 生成授权URL
    SSO-->>Backend: 返回授权URL
    Backend-->>Frontend: 返回授权URL
    Frontend->>User: 重定向到SSO登录页
    
    User->>SSO: 输入凭据登录
    SSO-->>User: 认证成功，重定向回调
    
    User->>Backend: 携带code/assertion访问回调
    Backend->>SSO: 验证并获取用户信息
    SSO-->>Backend: 返回用户profile
    
    Backend->>DB: 查询user_sso_mappings
    alt 找到映射
        DB-->>Backend: 返回关联用户
    else 未找到映射
        Backend->>DB: 通过email查询users
        alt 找到email匹配
            DB-->>Backend: 返回用户
            Backend->>DB: 创建user_sso_mappings记录
        else 未找到用户
            Backend->>DB: 创建新用户
            Backend->>DB: 创建user_sso_mappings记录
        end
    end
    
    Backend->>DB: 更新last_used_at
    Backend->>DB: 更新last_login_at
    Backend-->>Frontend: 返回JWT Token
    Frontend-->>User: 登录成功
```

### 5.5 各SSO协议的映射细节

#### 5.5.1 OAuth 2.0 映射

**示例配置** (sso\_configs.config):

```json
{
  "client_id": "your-client-id",
  "client_secret": "your-client-secret",
  "auth_url": "https://provider.com/oauth2/auth",
  "token_url": "https://provider.com/oauth2/token",
  "userinfo_url": "https://provider.com/oauth2/userinfo",
  "redirect_uri": "https://oneit.example.com/api/auth/oauth2/callback",
  "scopes": ["openid", "profile", "email"],
  "field_mapping": {
    "sso_uid": "sub",
    "email": "email",
    "username": "preferred_username",
    "name": "name",
    "department": "department"
  }
}
```

#### 5.5.2 SAML 2.0 映射

**示例配置**:

```json
{
  "entity_id": "https://oneit.example.com/saml/metadata",
  "acs_url": "https://oneit.example.com/api/auth/saml/acs",
  "idp_metadata_url": "https://idp.example.com/metadata",
  "certificate": "-----BEGIN CERTIFICATE-----\n...",
  "field_mapping": {
    "sso_uid": "name_id",
    "email": "http://schemas.xmlsoap.org/ws/2005/05/identity/claims/emailaddress",
    "username": "http://schemas.microsoft.com/identity/claims/displayname",
    "name": "http://schemas.xmlsoap.org/ws/2005/05/identity/claims/name",
    "department": "department"
  }
}
```

#### 5.5.3 LDAP 映射

**示例配置**:

```json
{
  "host": "ldap.example.com",
  "port": 389,
  "use_ssl": false,
  "bind_dn": "cn=admin,dc=example,dc=com",
  "bind_password": "password",
  "user_search_base": "ou=users,dc=example,dc=com",
  "user_search_filter": "(uid=%s)",
  "field_mapping": {
    "sso_uid": "entryUUID",
    "email": "mail",
    "username": "uid",
    "name": "cn",
    "department": "departmentNumber"
  }
}
```

### 5.6 用户同步策略

#### 5.6.1 登录时同步

每次用户通过SSO登录时：

1. 更新 `user_sso_mappings.profile_data` 为最新的SSO用户信息
2. 根据 `profile_data` 更新 `users` 表的可映射字段
3. 记录 `last_used_at` 和 `last_login_at`

#### 5.6.2 定时同步（可选）

对于LDAP等支持批量查询的SSO提供商：

- 支持定时任务批量同步用户信息
- 检测新增、变更、禁用的用户
- 自动更新本地用户状态

### 5.7 绑定与解绑

#### 绑定其他SSO账号

已登录用户可以绑定多个SSO账号：

1. 用户在个人设置中选择绑定SSO
2. 完成SSO认证流程
3. 验证该SSO账号未被其他用户绑定
4. 创建新的 `user_sso_mappings` 记录

#### 解绑SSO账号

1. 用户选择解绑某个SSO账号
2. 验证至少保留一种登录方式（防止无法登录）
3. 删除对应的 `user_sso_mappings` 记录

***

## 6. 核心功能模块设计

### 5.1 认证与SSO模块

#### 功能描述

支持多种SSO协议，实现统一身份认证。

#### 认证流程

1. 用户选择SSO登录方式
2. 重定向到第三方认证提供商
3. 获取认证回调
4. 验证用户身份
5. 签发JWT Token
6. 完成登录

#### API接口

- `POST /api/auth/oauth2/:provider` - OAuth 2.0登录
- `POST /api/auth/saml/acs` - SAML 2.0断言消费服务
- `POST /api/auth/ldap` - LDAP认证
- `POST /api/auth/logout` - 登出
- `GET /api/auth/me` - 获取当前用户信息

### 5.2 公告通知模块

#### 功能描述

- 发布IT公告
- 按优先级显示公告
- 公告搜索和筛选
- 已读/未读标记

#### API接口

- `GET /api/announcements` - 获取公告列表
- `GET /api/announcements/:id` - 获取公告详情
- `POST /api/announcements` - 创建公告（管理员）
- `PUT /api/announcements/:id` - 更新公告（管理员）
- `DELETE /api/announcements/:id` - 删除公告（管理员）

### 5.3 服务申请模块

#### 功能描述

- 提交IT服务申请
- 申请审批流程
- 申请状态跟踪
- 历史申请记录

#### 服务类型

- 设备申请
- 软件安装
- 网络开通
- 账号申请
- 其他

#### API接口

- `GET /api/service-requests` - 获取申请列表
- `GET /api/service-requests/:id` - 获取申请详情
- `POST /api/service-requests` - 提交申请
- `PUT /api/service-requests/:id` - 更新申请
- `PUT /api/service-requests/:id/approve` - 审批通过
- `PUT /api/service-requests/:id/reject` - 审批拒绝

### 5.4 权限管理模块

#### 功能描述

- 基于角色的访问控制（RBAC）
- 用户角色分配
- 权限验证中间件

#### 角色定义

- `admin`: 管理员（全权限）
- `approver`: 审批者（可审批服务申请）
- `user`: 普通用户（基本功能）

***

## 6. 前端设计

### 6.1 前端架构图

```mermaid
graph TB
    subgraph 应用层[应用入口]
        A[main.tsx]
        B[App.tsx]
    end
    
    subgraph 路由层[路由层]
        C[BrowserRouter]
        D[路由配置]
    end
    
    subgraph 布局层[布局层]
        E[Layout 组件]
        F[Header]
        G[Sidebar]
        H[Content]
    end
    
    subgraph 页面层[页面层]
        I[LoginPage]
        J[HomePage]
        K[AnnouncementDetailPage]
        L[ServiceRequestPage]
        M[RequestDetailPage]
        N[SettingsPage]
        O[AdminPage]
    end
    
    subgraph 组件层[组件层]
        P[AnnouncementCard]
        Q[ServiceRequestForm]
        R[SSOButton]
        S[UserMenu]
        T[SSOProviderList]
        U[RequestStatusBadge]
        V[CommentList]
    end
    
    subgraph 状态管理层[状态管理层]
        W[AuthContext]
        X[UserContext]
        Y[AnnouncementContext]
    end
    
    subgraph 服务层[服务层]
        Z[api/client]
        AA[authService]
        AB[announcementService]
        AC[requestService]
    end
    
    subgraph 工具层[工具层]
        AD[utils/helpers]
        AE[utils/constants]
        AF[hooks/useAuth]
        AG[hooks/useApi]
    end
    
    A --> B
    B --> C
    C --> D
    D --> E
    E --> F
    E --> G
    E --> H
    H --> I
    H --> J
    H --> K
    H --> L
    H --> M
    H --> N
    H --> O
    J --> P
    L --> Q
    I --> R
    F --> S
    N --> T
    L --> U
    M --> V
    B --> W
    B --> X
    J --> Y
    AA --> Z
    AB --> Z
    AC --> Z
    I --> AA
    J --> AB
    L --> AC
    M --> AC
    AF --> W
    AG --> Z
    AD --> AA
    AD --> AB
    AD --> AC
    AE --> AA
    AE --> AB
    AE --> AC
    
    style 应用层 fill:#e3f2fd
    style 路由层 fill:#bbdefb
    style 布局层 fill:#c8e6c9
    style 页面层 fill:#fff9c4
    style 组件层 fill:#ffe0b2
    style 状态管理层 fill:#f8bbd9
    style 服务层 fill:#e1bee7
    style 工具层 fill:#d1c4e9
```

### 6.2 目录结构

```
frontend/
├── public/
│   ├── favicon.ico
│   └── index.html
├── src/
│   ├── main.tsx                 # 应用入口
│   ├── App.tsx                  # 根组件
│   ├── vite-env.d.ts
│   ├── components/              # 通用组件
│   │   ├── layout/
│   │   │   ├── Layout.tsx
│   │   │   ├── Header.tsx
│   │   │   ├── Sidebar.tsx
│   │   │   └── Footer.tsx
│   │   ├── common/
│   │   │   ├── SSOButton.tsx
│   │   │   ├── UserMenu.tsx
│   │   │   ├── SSOProviderList.tsx
│   │   │   ├── RequestStatusBadge.tsx
│   │   │   └── CommentList.tsx
│   │   └── business/
│   │       ├── AnnouncementCard.tsx
│   │       └── ServiceRequestForm.tsx
│   ├── pages/                  # 页面组件
│   │   ├── LoginPage.tsx
│   │   ├── HomePage.tsx
│   │   ├── AnnouncementDetailPage.tsx
│   │   ├── ServiceRequestPage.tsx
│   │   ├── RequestDetailPage.tsx
│   │   ├── SettingsPage.tsx
│   │   └── AdminPage.tsx
│   ├── services/               # API服务
│   │   ├── api/
│   │   │   └── client.ts       # Axios实例配置
│   │   ├── authService.ts
│   │   ├── announcementService.ts
│   │   └── requestService.ts
│   ├── context/               # React Context
│   │   ├── AuthContext.tsx
│   │   ├── UserContext.tsx
│   │   └── AnnouncementContext.tsx
│   ├── hooks/                 # 自定义Hooks
│   │   ├── useAuth.ts
│   │   ├── useApi.ts
│   │   └── usePermissions.ts
│   ├── types/                 # TypeScript类型定义
│   │   ├── user.ts
│   │   ├── announcement.ts
│   │   ├── request.ts
│   │   └── api.ts
│   ├── utils/                 # 工具函数
│   │   ├── constants.ts
│   │   ├── helpers.ts
│   │   └── validators.ts
│   ├── router/                # 路由配置
│   │   └── index.tsx
│   └── styles/                # 全局样式
│       └── global.css
├── package.json
├── tsconfig.json
├── vite.config.ts
└── .env
```

### 6.3 路由设计

```mermaid
graph LR
    A[<b>/</b><br/>HomePage<br/>首页]
    B[<b>/login</b><br/>LoginPage<br/>登录]
    C[<b>/announcements/:id</b><br/>AnnouncementDetailPage<br/>公告详情]
    D[<b>/service-requests</b><br/>ServiceRequestPage<br/>服务申请]
    E[<b>/service-requests/:id</b><br/>RequestDetailPage<br/>申请详情]
    F[<b>/settings</b><br/>SettingsPage<br/>个人设置]
    G[<b>/admin</b><br/>AdminPage<br/>管理后台]
    
    B -->|登录成功| A
    A -->|点击公告| C
    A -->|服务申请| D
    D -->|查看详情| E
    A -->|个人设置| F
    A -->|管理员| G
    
    style B fill:#fff9c4
    style A fill:#c8e6c9
    style C fill:#c8e6c9
    style D fill:#c8e6c9
    style E fill:#c8e6c9
    style F fill:#c8e6c9
    style G fill:#ffe0b2
```

### 6.4 路由配置

```tsx
// src/router/index.tsx
import { createBrowserRouter, Navigate } from 'react-router-dom';
import App from '../App';
import LoginPage from '../pages/LoginPage';
import HomePage from '../pages/HomePage';
import AnnouncementDetailPage from '../pages/AnnouncementDetailPage';
import ServiceRequestPage from '../pages/ServiceRequestPage';
import RequestDetailPage from '../pages/RequestDetailPage';
import SettingsPage from '../pages/SettingsPage';
import AdminPage from '../pages/AdminPage';
import { ProtectedRoute } from '../components/common/ProtectedRoute';

const router = createBrowserRouter([
  {
    path: '/',
    element: <App />,
    children: [
      {
        index: true,
        element: (
          <ProtectedRoute>
            <HomePage />
          </ProtectedRoute>
        ),
      },
      {
        path: 'login',
        element: <LoginPage />,
      },
      {
        path: 'announcements/:id',
        element: (
          <ProtectedRoute>
            <AnnouncementDetailPage />
          </ProtectedRoute>
        ),
      },
      {
        path: 'service-requests',
        element: (
          <ProtectedRoute>
            <ServiceRequestPage />
          </ProtectedRoute>
        ),
      },
      {
        path: 'service-requests/:id',
        element: (
          <ProtectedRoute>
            <RequestDetailPage />
          </ProtectedRoute>
        ),
      },
      {
        path: 'settings',
        element: (
          <ProtectedRoute>
            <SettingsPage />
          </ProtectedRoute>
        ),
      },
      {
        path: 'admin',
        element: (
          <ProtectedRoute requireAdmin>
            <AdminPage />
          </ProtectedRoute>
        ),
      },
      {
        path: '*',
        element: <Navigate to="/" replace />,
      },
    ],
  },
]);

export default router;
```

### 6.5 状态管理设计

#### AuthContext - 认证状态

```tsx
// src/context/AuthContext.tsx
import { createContext, useContext, useReducer, ReactNode } from 'react';

interface AuthState {
  isAuthenticated: boolean;
  user: User | null;
  token: string | null;
  loading: boolean;
}

interface AuthContextType extends AuthState {
  login: (token: string, user: User) => void;
  logout: () => void;
}

const AuthContext = createContext<AuthContextType | undefined>(undefined);

export const AuthProvider: React.FC<{ children: ReactNode }> = ({ children }) => {
  // 实现认证状态管理
};

export const useAuth = () => {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error('useAuth must be used within an AuthProvider');
  }
  return context;
};
```

### 6.6 页面结构

1. **登录页** (`/login`) - SSO登录选择
2. **首页** (`/`) - 公告列表
3. **公告详情页** (`/announcements/:id`) - 公告详情
4. **服务申请页** (`/service-requests`) - 申请列表和新建
5. **申请详情页** (`/service-requests/:id`) - 申请详情
6. **个人设置页** (`/settings`) - 绑定/解绑SSO账号
7. **管理后台** (`/admin`) - 管理员功能

### 6.7 组件设计

- `Layout` - 布局组件（Header、Sidebar、Content）
- `AnnouncementCard` - 公告卡片
- `ServiceRequestForm` - 服务申请表单
- `SSOButton` - SSO登录按钮
- `UserMenu` - 用户菜单
- `SSOProviderList` - SSO提供商列表
- `RequestStatusBadge` - 申请状态标签
- `CommentList` - 评论列表
- `ProtectedRoute` - 路由保护组件

***

## 7. API设计规范

### 7.1 响应格式

```json
{
  "success": true,
  "data": {},
  "message": "操作成功"
}
```

### 7.2 错误响应

```json
{
  "success": false,
  "error": {
    "code": "ERROR_CODE",
    "message": "错误描述"
  }
}
```

***

## 8. 部署方案

### 8.1 传统部署

- **前端**: 构建后部署到Nginx
- **后端**: Go二进制直接运行
- **数据库**: SQLite文件

### 8.2 环境要求

- Node.js 18+ (前端构建)
- Go 1.21+ (后端编译)
- Nginx (可选，用于前端托管和反向代理)

***

## 9. 安全考虑

1. **认证安全**: JWT Token + 过期时间 + 刷新机制
2. **密码安全**: 不存储密码（SSO）
3. **HTTPS**: 生产环境强制HTTPS
4. **CORS**: 跨域请求控制
5. **输入验证**: 前后端双重验证
6. **SQL注入防护**: 使用GORM参数化查询

***

## 10. 后续扩展规划

1. **消息通知**: 邮件、站内信、钉钉/企业微信通知
2. **知识库**: IT知识文档管理
3. **监控告警**: 系统监控和告警
4. **资产管理**: IT设备和软件资产管理
5. **报表统计**: 使用数据统计和报表

