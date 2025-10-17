# OAuth 2.0 授权服务器

这是一个用于调试的OAuth 2.0授权服务器，提供完整的OAuth 2.0授权码流程实现。

## 功能特性

- ✅ OAuth 2.0 授权码流程
- ✅ JWT 访问令牌
- ✅ 用户信息获取
- ✅ 模拟用户和客户端数据
- ✅ Web界面登录
- ✅ 调试端点
- ✅ 自动清理过期令牌

## 快速开始

### 1. 安装依赖

```bash
cd oauth_server
go mod tidy
```

### 2. 启动服务器

```bash
go run main.go
```

服务器将在 `http://localhost:8080` 启动。

### 3. 访问Web界面

打开浏览器访问 `http://localhost:8080` 查看服务器状态和测试信息。

## API 端点

### OAuth 2.0 标准端点

| 方法 | 端点 | 描述 |
|------|------|------|
| GET | `/oauth/authorize` | 授权端点 |
| POST | `/oauth/token` | 令牌端点 |
| GET | `/oauth/userinfo` | 用户信息端点 |

### 调试端点

| 方法 | 端点 | 描述 |
|------|------|------|
| GET | `/debug/users` | 获取所有用户列表 |
| GET | `/debug/clients` | 获取所有客户端列表 |
| GET | `/health` | 健康检查 |

## 测试数据

### 测试用户

| 用户名 | 密码 | 姓名 | 部门 |
|--------|------|------|------|
| admin | 123456 | 系统管理员 | 信息技术部 |
| zhangsan | 123456 | 张三 | 业务部门 |
| lisi | 123456 | 李四 | 技术部门 |
| wangwu | 123456 | 王五 | 财务部门 |
| zhaoliu | 123456 | 赵六 | 人事部门 |

### 测试客户端

| Client ID | Client Secret | 应用名称 | Redirect URI |
|-----------|---------------|----------|--------------|
| 10000 | 22222 | 应用运营平台 | https://mos.zhizhangyi.com/server/oauth/callback |
| 10001 | 33333 | 测试应用 | http://localhost:3000/callback |
| 10002 | 44444 | 移动应用 | com.example.app://callback |

## OAuth 2.0 授权流程

### 1. 授权请求

```
GET /oauth/authorize?response_type=code&client_id=10000&redirect_uri=http://localhost:3000/callback&scope=read:user&state=test123
```

### 2. 用户登录

如果用户未登录，会跳转到登录页面：
```
GET /login?client_id=10000&redirect_uri=http://localhost:3000/callback&scope=read:user&state=test123
```

### 3. 获取授权码

登录成功后，会重定向到客户端并携带授权码：
```
http://localhost:3000/callback?code=AUTHORIZATION_CODE&state=test123
```

### 4. 交换访问令牌

```
POST /oauth/token
Content-Type: application/x-www-form-urlencoded

grant_type=authorization_code&code=AUTHORIZATION_CODE&client_id=10000&client_secret=22222&redirect_uri=http://localhost:3000/callback
```

响应：
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "token_type": "Bearer",
  "expires_in": 3600,
  "scope": "read:user"
}
```

### 5. 获取用户信息

```
GET /oauth/userinfo
Authorization: Bearer ACCESS_TOKEN
```

响应：
```json
{
  "id": "1001",
  "username": "admin",
  "email": "admin@example.com",
  "display_name": "系统管理员",
  "avatar": "https://via.placeholder.com/100x100?text=Admin",
  "department": "信息技术部",
  "position": "系统管理员",
  "phone": "13800138001"
}
```

## 配置

### 环境变量

| 变量名 | 默认值 | 描述 |
|--------|--------|------|
| OAUTH_PORT | 8080 | 服务器端口 |
| OAUTH_HOST | localhost | 服务器主机 |
| JWT_SECRET | oauth_server_secret_key_2024 | JWT密钥 |
| JWT_EXPIRES | 3600 | JWT过期时间（秒） |
| AUTH_CODE_EXPIRES | 600 | 授权码过期时间（秒） |
| TOKEN_EXPIRES | 3600 | 访问令牌过期时间（秒） |

### 配置文件

创建 `config.yaml` 文件来自定义配置：

```yaml
server:
  port: "8080"
  host: "localhost"

jwt:
  secret: "your-secret-key"
  expires: 3600

oauth:
  auth_code_expires: 600
  token_expires: 3600
```

## 与主应用集成

这个OAuth服务器可以与主应用 `application_operation_platform` 集成：

1. 修改主应用的 `settings.yaml` 中的OAuth配置：
```yaml
oauth:
  base_url: "http://localhost:8080/oauth"
  client_id: "10000"
  client_secret: "22222"
  redirect_url: "https://mos.zhizhangyi.com/server/oauth/callback"
```

2. 确保OAuth服务器运行在 `http://localhost:8080`

3. 测试完整的OAuth流程

## 开发说明

### 项目结构

```
oauth_server/
├── main.go                 # 主入口
├── config/                 # 配置管理
│   └── config.go
├── models/                 # 数据模型
│   └── user.go
├── data/                   # 模拟数据
│   └── mock_data.go
├── services/               # 业务逻辑
│   └── auth_service.go
├── handlers/               # HTTP处理器
│   └── auth_handler.go
├── routers/                # 路由配置
│   └── routes.go
├── templates/              # HTML模板
│   ├── index.html
│   ├── login.html
│   └── error.html
└── go.mod                  # Go模块文件
```

### 扩展功能

- 添加数据库支持
- 实现刷新令牌
- 添加权限管理
- 实现客户端管理界面
- 添加审计日志

## 故障排除

### 常见问题

1. **端口被占用**
   - 修改环境变量 `OAUTH_PORT` 或配置文件中的端口

2. **JWT验证失败**
   - 检查JWT密钥配置是否一致

3. **授权码过期**
   - 检查系统时间是否正确
   - 调整 `AUTH_CODE_EXPIRES` 配置

4. **客户端验证失败**
   - 检查 `client_id` 和 `client_secret` 是否正确
   - 检查 `redirect_uri` 是否匹配

## 许可证

MIT License
