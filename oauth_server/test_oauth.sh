#!/bin/bash

echo "OAuth 2.0 授权流程测试"
echo

echo "1. 测试授权端点..."
curl -s "http://localhost:8080/oauth/authorize?response_type=code&client_id=10000&redirect_uri=http://localhost:3000/callback&scope=read:user&state=test123"
echo
echo

echo "2. 测试健康检查..."
curl -s "http://localhost:8080/health"
echo
echo

echo "3. 测试用户列表..."
curl -s "http://localhost:8080/debug/users"
echo
echo

echo "4. 测试客户端列表..."
curl -s "http://localhost:8080/debug/clients"
echo
echo

echo "测试完成！"
echo
echo "要测试完整的OAuth流程，请："
echo "1. 在浏览器中访问: http://localhost:8080"
echo "2. 点击"测试授权流程"链接"
echo "3. 使用测试账户登录（如: admin/123456）"
echo "4. 查看重定向结果"
