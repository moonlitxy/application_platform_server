package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	// 启动服务器
	go func() {
		main()
	}()

	// 等待服务器启动
	time.Sleep(2 * time.Second)

	// 测试健康检查
	resp, err := http.Get("http://localhost:8080/health")
	if err != nil {
		fmt.Printf("健康检查失败: %v\n", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == 200 {
		fmt.Println("✅ OAuth服务器启动成功！")
		fmt.Println("🌐 访问地址: http://localhost:8080")
		fmt.Println("📖 查看文档: http://localhost:8080")
		fmt.Println("🔧 调试端点: http://localhost:8080/debug/users")
	} else {
		fmt.Printf("❌ 服务器响应异常: %d\n", resp.StatusCode)
	}
}
