**`application_operation_platform` 概述**

**1. 功能**
`application_operation_platform` 是一个应用运营平台，提供对应用程序的各项管理和运营功能。它可能包括用户管理、产品管理、日志管理、目录管理等模块，旨在帮助管理员高效地管理和监控应用程序。

**2. 技术栈**
*   **后端框架**: Go 语言
*   **Web 框架**: Gin
*   **数据库**: MySQL、Redis (根据 `core/db.go` 和 `core/redis.go` 推断)
*   **API 文档**: Swagger (根据 `docs/` 目录推断)

**3. 主要模块**
*   **`main.go`**: 应用程序入口，负责初始化配置、数据库连接、路由和启动服务。
*   **`api/`**: 存放各个业务模块的 API 接口实现，例如 `user_api` (用户管理)、`product_api` (产品管理)、`log_api` (日志管理) 等。
*   **`config/`**: 配置文件加载和管理，可能包含数据库配置、Redis 配置、日志配置等。
*   **`core/`**: 核心组件，如 `config.go` (配置)、`db.go` (数据库连接)、`logger.go` (日志)、`redis.go` (Redis 连接)。
*   **`docs/`**: 存放 Swagger API 文档相关文件。
*   **`flags/`**: 命令行参数处理，可能用于数据库迁移、用户初始化等。
*   **`global/`**: 全局变量和常量定义。
*   **`middleware/`**: 中间件，如 `log_middleware.go` (日志中间件)、`oauth_auth_middleware.go` (OAuth 认证中间件)。
*   **`models/`**: 数据库模型定义，如 `user_model.go` (用户模型)、`product.go` (产品模型)、`log_model.go` (日志模型) 等。
*   **`routers/`**: 定义各个业务模块的路由，如 `user_routers.go`、`product_routers.go` 等。
*   **`service/`**: 业务逻辑层，实现各个业务模块的具体逻辑。
*   **`utilsTools/`**: 工具类，如 `captcha` (验证码)、`jwts` (JWT 工具)、`pwd` (密码处理) 等。

**4. API 接口 (根据 `routers/` 和 `api/` 目录推断)**
*   **用户管理**:
    *   `/server/user/create` (POST): 创建用户
    *   `/server/user/list` (GET): 获取用户列表
    *   `/server/user/info` (GET): 获取用户信息
    *   `/server/user/remove` (DELETE): 删除用户
*   **OAuth 相关**:
    *   `/server/oauth/login` (GET): 启动 OAuth 登录流程
    *   `/server/oauth/callback` (GET): OAuth 回调处理
    *   `/server/oauth/logout` (GET): 用户登出
*   **产品管理**:
    *   `/server/indicators` (GET): 获取指标列表
    *   `/server/researchReport` (GET): 获取研究报告列表
    *   `/server/patentSoftware` (GET): 获取专利软件列表
    *   `/server/softwareCopyright` (GET): 获取软件著作权列表
    *   `/server/industryStandard` (GET): 获取行业标准列表
    *   `/server/website_links` (GET): 获取网站链接列表
*   **验证码**:
    *   `/server/captcha` (GET): 获取验证码
*   **日志管理**:
    *   `/server/log/login` (GET): 获取登录日志