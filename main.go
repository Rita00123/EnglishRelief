package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	// 设置静态文件服务
	fs := http.FileServer(http.Dir("."))
	http.Handle("/", fs)

	// 获取端口,默认8080
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// 打印访问信息
	fmt.Printf("===========================================\n")
	fmt.Printf("🚀 English Relief 服务已启动!\n")
	fmt.Printf("===========================================\n")
	fmt.Printf("本地访问: http://localhost:%s\n", port)
	fmt.Printf("局域网访问: http://0.0.0.0:%s\n", port)
	fmt.Printf("===========================================\n")
	fmt.Printf("按 Ctrl+C 停止服务\n")
	fmt.Printf("===========================================\n\n")

	// 启动服务器
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
