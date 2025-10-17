# OAuth2.0 集成设计文档

## 1. 项目概述

### 1.1 背景
基于用户提供的5张UI界面图片，需要在第三方应用 `application_operation_platform` 中展示来自授权服务器 `oauth_server` 的数据资源，包括：
- 统计指标（研究报告、专利数量、软件著作权等）
- 研究报告列表
- 发明专利列表  
- 软件著作权列表
- 行业标准列表
- 网站链接列表

### 1.2 目标
1. 实现标准OAuth2.0授权码流程
2. 在授权服务器中提供资源API
3. 在第三方应用中实现OAuth客户端功能
4. 确保数据安全传输和访问控制

## 2. 系统架构设计

### 2.1 整体架构
```
┌─────────────────────┐    OAuth2.0     ┌─────────────────────┐
│                     │   Authorization  │                     │
│  oauth_server       │◄────────────────►│ application_        │
│  (授权服务器)        │                  │ operation_platform  │
│  Port: 8080         │                  │ (第三方应用)         │
│                     │                  │ Port: 8082          │
└─────────────────────┘                  └─────────────────────┘
         │                                         │
         │                                         │
         ▼                                         ▼
┌─────────────────────┐                  ┌─────────────────────┐
│   Resource APIs     │                  │   Frontend Pages    │
│   - 统计指标         │                  │   - 产品管理页面     │
│   - 研究报告         │                  │   - 数据展示        │
│   - 发明专利         │                  │   - 分页功能        │
│   - 软件著作权       │                  │   - 搜索过滤        │
│   - 行业标准         │                  └─────────────────────┘
│   - 网站链接         │
└─────────────────────┘
```

### 2.2 服务职责划分

#### oauth_server (授权服务器)
- **端口**: 8080
- **职责**:
  - OAuth2.0标准授权流程
  - 用户认证和授权
  - 访问令牌管理
  - 资源API提供
  - 数据存储和管理

#### application_operation_platform (第三方应用)
- **端口**: 8082  
- **职责**:
  - OAuth2.0客户端实现
  - 前端页面展示
  - 用户交互处理
  - 数据请求和缓存

## 3. OAuth2.0 授权流程设计

### 3.1 标准授权码流程
```
用户浏览器          第三方应用          授权服务器
     │                  │                  │
     │ 1. 访问受保护资源   │                  │
     ├─────────────────►│                  │
     │                  │ 2. 重定向到授权页面 │
     │                  ├─────────────────►│
     │ 3. 显示授权页面     │                  │
     │◄─────────────────┼─────────────────┤
     │ 4. 用户授权        │                  │
     ├─────────────────────────────────────►│
     │                  │ 5. 返回授权码      │
     │◄─────────────────┼─────────────────┤
     │ 6. 携带授权码访问   │                  │
     ├─────────────────►│                  │
     │                  │ 7. 用授权码换取token │
     │                  ├─────────────────►│
     │                  │ 8. 返回access_token │
     │                  │◄─────────────────┤
     │                  │ 9. 用token请求资源  │
     │                  ├─────────────────►│
     │                  │ 10. 返回资源数据    │
     │                  │◄─────────────────┤
     │ 11. 展示数据       │                  │
     │◄─────────────────┤                  │
```

### 3.2 本地化地址配置
将原有的外部地址改为本地测试地址：

| 原地址 | 本地地址 | 用途 |
|--------|----------|------|
| `https://id.mwr.cn/cas/oauth2.0/authorize` | `http://localhost:8080/oauth/authorize` | 获取授权码 |
| `https://id.mwr.cn/cas/oauth2.0/accessToken` | `http://localhost:8080/oauth/token` | 获取访问令牌 |
| `https://id.mwr.cn/cas/oauth2.0/profile` | `http://localhost:8080/oauth/userinfo` | 获取用户信息 |
| `https://id.mwr.cn/cas/logout` | `http://localhost:8080/oauth/logout` | 登出 |

## 4. API 设计

### 4.1 授权服务器 API (oauth_server)

#### 4.1.1 OAuth2.0 标准端点
```go
// 授权端点
GET /oauth/authorize
参数:
- response_type: "code" (固定值)
- client_id: 客户端ID
- redirect_uri: 回调地址
- state: 防CSRF状态值
- scope: 权限范围

// 令牌端点  
POST /oauth/token
参数:
- grant_type: "authorization_code" (固定值)
- client_id: 客户端ID
- client_secret: 客户端密钥
- code: 授权码
- redirect_uri: 回调地址

// 用户信息端点
GET /oauth/userinfo
Headers:
- Authorization: Bearer {access_token}

// 登出端点
GET /oauth/logout?service={redirect_uri}
```

#### 4.1.2 资源 API 端点
```go
// 统计指标
GET /api/v1/indicators
Headers: Authorization: Bearer {access_token}
Response: {
  "code": 200,
  "data": {
    "research_reports": 500,
    "patents": 12000, 
    "copyrights": 30,
    "standards": 500,
    "website_links": 12000
  }
}

// 研究报告列表
GET /api/v1/research-reports?page=1&size=10&search=""
Headers: Authorization: Bearer {access_token}
Response: {
  "code": 200,
  "data": {
    "list": [...],
    "total": 1203,
    "page": 1,
    "size": 10
  }
}

// 发明专利列表
GET /api/v1/patents?page=1&size=10&search=""
Headers: Authorization: Bearer {access_token}

// 软件著作权列表  
GET /api/v1/software-copyrights?page=1&size=10&search=""
Headers: Authorization: Bearer {access_token}

// 行业标准列表
GET /api/v1/industry-standards?page=1&size=10&search=""
Headers: Authorization: Bearer {access_token}

// 网站链接列表
GET /api/v1/website-links?page=1&size=10&search=""
Headers: Authorization: Bearer {access_token}
```

### 4.2 第三方应用 API (application_operation_platform)

#### 4.2.1 OAuth客户端端点
```go
// 发起授权
GET /oauth/login
功能: 重定向到授权服务器

// 授权回调
GET /oauth/callback?code={code}&state={state}
功能: 处理授权码，获取访问令牌

// 登出
GET /oauth/logout
功能: 清除本地会话，重定向到授权服务器登出
```

#### 4.2.2 代理资源端点
```go
// 代理统计指标请求
GET /server/resources/indicators
功能: 使用存储的access_token请求授权服务器数据

// 代理研究报告请求
GET /server/resources/research-reports
功能: 代理分页请求到授权服务器

// 其他资源代理端点...
```

## 5. 数据模型设计

### 5.1 OAuth相关模型

#### 5.1.1 客户端信息 (oauth_server)
```go
type OAuthClient struct {
    ID           string    `json:"id" gorm:"primaryKey"`
    ClientID     string    `json:"client_id" gorm:"uniqueIndex"`
    ClientSecret string    `json:"client_secret"`
    Name         string    `json:"name"`
    RedirectURIs []string  `json:"redirect_uris" gorm:"type:json"`
    Scopes       []string  `json:"scopes" gorm:"type:json"`
    Status       int       `json:"status"` // 1:启用 0:禁用
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
}
```

#### 5.1.2 授权码 (oauth_server)
```go
type AuthorizationCode struct {
    Code        string    `json:"code" gorm:"primaryKey"`
    ClientID    string    `json:"client_id"`
    UserID      string    `json:"user_id"`
    RedirectURI string    `json:"redirect_uri"`
    Scopes      []string  `json:"scopes" gorm:"type:json"`
    ExpiresAt   time.Time `json:"expires_at"`
    CreatedAt   time.Time `json:"created_at"`
}
```

#### 5.1.3 访问令牌 (oauth_server)
```go
type AccessToken struct {
    Token     string    `json:"token" gorm:"primaryKey"`
    ClientID  string    `json:"client_id"`
    UserID    string    `json:"user_id"`
    Scopes    []string  `json:"scopes" gorm:"type:json"`
    ExpiresAt time.Time `json:"expires_at"`
    CreatedAt time.Time `json:"created_at"`
}
```

### 5.2 资源数据模型

#### 5.2.1 研究报告
```go
type ResearchReport struct {
    ID          int       `json:"id" gorm:"primaryKey"`
    Title       string    `json:"title"`
    Author      string    `json:"author"`
    Institution string    `json:"institution"`
    PublishDate time.Time `json:"publish_date"`
    Summary     string    `json:"summary"`
    FileURL     string    `json:"file_url"`
    Status      int       `json:"status"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}
```

#### 5.2.2 发明专利
```go
type Patent struct {
    ID            int       `json:"id" gorm:"primaryKey"`
    Title         string    `json:"title"`
    PatentNumber  string    `json:"patent_number" gorm:"uniqueIndex"`
    Applicant     string    `json:"applicant"`
    ApplicationDate time.Time `json:"application_date"`
    Status        string    `json:"status"`
    Description   string    `json:"description"`
    CreatedAt     time.Time `json:"created_at"`
    UpdatedAt     time.Time `json:"updated_at"`
}
```

#### 5.2.3 软件著作权
```go
type SoftwareCopyright struct {
    ID              int       `json:"id" gorm:"primaryKey"`
    SoftwareName    string    `json:"software_name"`
    RegistrationNumber string `json:"registration_number" gorm:"uniqueIndex"`
    CopyrightOwner  string    `json:"copyright_owner"`
    Developer       string    `json:"developer"`
    RegistrationDate time.Time `json:"registration_date"`
    Version         string    `json:"version"`
    CreatedAt       time.Time `json:"created_at"`
    UpdatedAt       time.Time `json:"updated_at"`
}
```

#### 5.2.4 行业标准
```go
type IndustryStandard struct {
    ID           int       `json:"id" gorm:"primaryKey"`
    StandardName string    `json:"standard_name"`
    StandardNumber string  `json:"standard_number" gorm:"uniqueIndex"`
    Organization string    `json:"organization"`
    PublishDate  time.Time `json:"publish_date"`
    Status       string    `json:"status"`
    Description  string    `json:"description"`
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
}
```

#### 5.2.5 网站链接
```go
type WebsiteLink struct {
    ID          int       `json:"id" gorm:"primaryKey"`
    Title       string    `json:"title"`
    URL         string    `json:"url"`
    Category    string    `json:"category"`
    Description string    `json:"description"`
    Status      int       `json:"status"` // 1:有效 0:无效
    ClickCount  int       `json:"click_count"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}
```

## 6. 安全设计

### 6.1 OAuth2.0 安全措施
1. **授权码有效期**: 10秒内过期
2. **访问令牌有效期**: 7776000秒 (90天)
3. **CSRF防护**: 使用state参数
4. **HTTPS传输**: 生产环境必须使用HTTPS
5. **客户端认证**: client_secret验证

### 6.2 API安全措施
1. **令牌验证**: 所有资源API需要有效的access_token
2. **权限控制**: 基于scopes的细粒度权限
3. **请求限流**: 防止API滥用
4. **日志审计**: 记录所有API访问日志

## 7. 前端集成设计

### 7.1 OAuth授权流程集成
```javascript
// 发起授权
function initiateOAuth() {
    const params = new URLSearchParams({
        response_type: 'code',
        client_id: 'application_operation_platform',
        redirect_uri: 'http://localhost:8082/oauth/callback',
        state: generateRandomState(),
        scope: 'read write'
    });
    
    window.location.href = `http://localhost:8080/oauth/authorize?${params}`;
}

// 处理授权回调
function handleOAuthCallback() {
    const urlParams = new URLSearchParams(window.location.search);
    const code = urlParams.get('code');
    const state = urlParams.get('state');
    
    if (code && validateState(state)) {
        // 发送到后端处理
        exchangeCodeForToken(code);
    }
}
```

### 7.2 资源请求集成
```javascript
// 带令牌的API请求
async function fetchResourceData(endpoint, params = {}) {
    const token = localStorage.getItem('access_token');
    
    const response = await fetch(`/server/resources/${endpoint}`, {
        method: 'GET',
        headers: {
            'Authorization': `Bearer ${token}`,
            'Content-Type': 'application/json'
        },
        ...params
    });
    
    if (response.status === 401) {
        // 令牌过期，重新授权
        initiateOAuth();
        return;
    }
    
    return response.json();
}
```

## 8. 部署和配置

### 8.1 环境配置
```yaml
# oauth_server/config.yaml
oauth:
  clients:
    - client_id: "application_operation_platform"
      client_secret: "your_client_secret_here"
      name: "应用运营平台"
      redirect_uris:
        - "http://localhost:8082/oauth/callback"
      scopes: ["read", "write"]
      
# application_operation_platform/settings.yaml  
oauth:
  client_id: "application_operation_platform"
  client_secret: "your_client_secret_here"
  auth_server_url: "http://localhost:8080"
  redirect_uri: "http://localhost:8082/oauth/callback"
```

### 8.2 数据库初始化
```sql
-- 在oauth_server中创建必要的表
CREATE TABLE oauth_clients (...);
CREATE TABLE authorization_codes (...);
CREATE TABLE access_tokens (...);
CREATE TABLE research_reports (...);
CREATE TABLE patents (...);
CREATE TABLE software_copyrights (...);
CREATE TABLE industry_standards (...);
CREATE TABLE website_links (...);
```

## 9. 测试计划

### 9.1 OAuth流程测试
1. 授权码获取测试
2. 令牌交换测试  
3. 资源访问测试
4. 令牌过期处理测试
5. 错误场景测试

### 9.2 API功能测试
1. 各资源API的CRUD操作
2. 分页和搜索功能
3. 权限验证测试
4. 性能压力测试

## 10. 开发计划

### 阶段一: OAuth服务器改造 (oauth_server)
1. 实现标准OAuth2.0端点
2. 添加客户端管理
3. 实现令牌管理
4. 添加资源API

### 阶段二: 第三方应用改造 (application_operation_platform)  
1. 实现OAuth客户端功能
2. 添加资源代理端点
3. 更新中间件和认证逻辑

### 阶段三: 前端集成
1. 更新授权流程
2. 修改资源请求逻辑
3. 优化用户体验

### 阶段四: 测试和优化
1. 功能测试
2. 性能优化
3. 安全加固
4. 文档完善

---

本设计文档为OAuth2.0集成提供了完整的技术方案，确保系统的安全性、可扩展性和用户体验。