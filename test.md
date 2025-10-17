整体顺序（本地联调）
1) 用户在业务系统发起登录 → 跳转到授权服务器
2) 用户登录并同意授权 → 授权服务器回跳业务系统并带回code
3) 业务系统用code向授权服务器换取access_token
4) 业务系统用access_token向授权服务器获取用户信息
业务系统（application_operation_platform）侧接口
1. 发起登录
方法: GET
URL: http://localhost:8082/server/oauth/login
参数: 无（内部会生成并保存 state，并跳转到授权服务器的authorize）
返回: 302 跳转
2. 授权回调（接收code）
方法: GET
URL: http://localhost:8082/server/oauth/callback
参数:
code: 授权码（必填）
state: 防CSRF随机串（必填，需与发起登录时保存的值一致）
行为: 后端内部调用授权服务器的/oauth/accessToken与/oauth/profile，并返回本系统的 jwt_token、access_token、user
3. 受保护业务接口（示例）
方法: GET
URL: http://localhost:8082/server/user/info
头: Authorization: Bearer {jwt_token}（注意：此处是业务系统自己的JWT）
说明: 仅示例，真实权限点按业务需要
4. 登出（可选）
方法: GET
URL: http://localhost:8082/server/oauth/logout
授权服务器（oauth_server）侧接口
A. 授权端点（获取Authorization Code）
方法: GET
URL: http://localhost:8080/oauth/authorize
参数:
response_type=code（必填）
client_id=10000（必填）
redirect_uri=http://localhost:8082/server/oauth/callback（必填，需与注册一致）
state=随机串（建议必填，强校验）
scope=权限范围（可选）
返回: 302 跳转到 redirect_uri?code=...&state=...
B. 令牌端点（用code换access_token）
方法: GET 或 POST（均已支持，建议POST）
URL: http://localhost:8080/oauth/accessToken
参数:
grant_type=authorization_code（必填）
client_id=10000（必填）
client_secret=22222（必填）
code=授权码（必填）
redirect_uri=http://localhost:8082/server/oauth/callback（必填，需与A步骤一致）
返回: 文本（URL编码）
access_token=xxxx&expires_in=3600
C. 用户信息端点（用access_token取资源）
方法: GET
URL（两种其一）:
http://localhost:8080/oauth/profile?access_token={access_token}
或 头部 Authorization: Bearer {access_token}
返回: JSON（按水利部统一身份接口约定的键值，示例字段如 SSOUser.id、SSOUser.userName、SSOUser.depCode 等）
本地测试用示例请求（按顺序）
步骤1（由业务系统自动跳转发起，无需手写）:
GET http://localhost:8080/oauth/authorize?response_type=code&client_id=10000&redirect_uri=http://localhost:8082/server/oauth/callback&state=xyz
步骤2（业务系统后端内部发起，若手动测试可用）:
POST http://localhost:8080/oauth/accessToken
Content-Type: application/x-www-form-urlencoded
body: grant_type=authorization_code&client_id=10000&client_secret=22222&code={上一步回调的code}&redirect_uri=http://localhost:8082/server/oauth/callback
步骤3（获取用户信息，手动测试）:
GET http://localhost:8080/oauth/profile?access_token={access_token}
或 GET http://localhost:8080/oauth/profile + 头 Authorization: Bearer {access_token}
如需我生成 Postman/HTTPie/cURL 脚本，或用浏览器一步步验证并截图，请告诉我你偏好的工具。