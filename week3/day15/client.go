package main

import (
	"fmt"
	"io"
	"log"
	"net"
)

// 使用 net.Dial("tcp", "127.0.0.1:8080") 连接 Server。
// 连接失败时记录错误并退出。
// 使用 defer conn.Close()。
// 发送字符串：Hello TCP Server!
// 使用 writeAll 的思路确保数据完整写入。
// 创建 1024 字节 Buffer。
// 使用 conn.Read 接收 Echo 数据。
// 输出接收到的内容。
// 正确处理错误。

func main() {
	conn, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		log.Printf("client connect server failed: %v\n", err)
		return
	}
	defer conn.Close()

	err = writeAll(conn, []byte("Hello TCP Server!"))
	if err != nil {
		log.Printf("client write data failed: %v\n", err)
		return
	}
	data := make([]byte, 1024)
	n, err := io.ReadFull(conn, data)
	if err != nil {
		log.Printf("client receive data failed: %v\n", err)
		return
	}

	if n > 0 {
		fmt.Printf("client receive data: %v\n", string(data[:n]))
	}
}
