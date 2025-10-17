**`oauth_server` 概述**

**1. 功能**
`oauth_server` 是一个 OAuth 2.0 授权服务器，负责用户身份认证、授权管理和令牌发放。它为客户端应用提供安全的认证和授权机制，允许用户通过统一的身份验证服务访问受保护的资源。

**2. 技术栈**
*   **后端框架**: Go 语言
*   **Web 框架**: Gin (根据项目结构推断)
*   **数据库**: 未明确，但通常会使用 MySQL、PostgreSQL 或 Redis 存储用户信息和令牌信息。
*   **模板引擎**: HTML 模板 (用于登录页面、授权页面等)

**3. 主要模块**
*   **`main.go`**: 应用程序入口，负责初始化配置、路由和启动服务。
*   **`config/config.go`**: 配置文件加载和管理，可能包含 OAuth 客户端信息、数据库连接等。
*   **`data/mock_data.go`**: 模拟数据，可能用于开发和测试阶段的用户数据。
*   **`handlers/auth_handler.go`**: 处理 OAuth 相关的请求，如授权码请求、令牌请求、用户信息请求等。
*   **`models/user.go`**: 用户模型定义，包含用户ID、用户名、密码等信息。
*   **`routers/routes.go`**: 定义 OAuth 服务的路由，包括授权端点、令牌端点、用户信息端点等。
*   **`services/auth_service.go`**: 业务逻辑层，处理用户认证、令牌生成和验证等核心逻辑。
*   **`templates/`**: 存放 HTML 模板文件，如 `login.html` (登录页面)、`error.html` (错误页面) 等。

**4. API 接口 (根据 `routers/routes.go` 和 `handlers/auth_handler.go` 推断)**
*   **`/login` (GET/POST)**: 用户登录页面和登录处理。
*   **`/authorize` (GET)**: 授权端点，用于获取授权码。
*   **`/token` (POST)**: 令牌端点，用于获取访问令牌和刷新令牌。
*   **`/userinfo` (GET)**: 用户信息端点，用于获取用户基本信息。