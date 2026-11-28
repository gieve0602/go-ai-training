package main

import (
	"net"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 使用真实 TCP Loopback。
// 服务端调用 handleConnection(conn)。
// 客户端连续发送 "Hello"、"World" 两条消息。
// 客户端调用 CloseWrite()。
// 客户端连续读取两条响应。
// 验证响应分别为 "Hello" 和 "World"。
// 验证服务端正常结束。
func TestHandleConnectionMultipleMessages(t *testing.T) {
	var wg sync.WaitGroup
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer listener.Close()
	wg.Go(func() {
		conn, err := listener.Accept()
		assert.NoError(t, err)
		err2 := handleConnection(conn)
		assert.NoError(t, err2)
	})

	wg.Go(func() {
		client, err := net.Dial("tcp", listener.Addr().String())
		require.NoError(t, err)
		defer client.Close()
		err1 := WriteMessage(client, []byte("Hello"))
		assert.NoError(t, err1)
		err2 := WriteMessage(client, []byte("World"))
		assert.NoError(t, err2)
		tcpConn := client.(*net.TCPConn)
		err3 := tcpConn.CloseWrite()
		assert.NoError(t, err3)
		res1, err4 := ReadMessage(client)
		assert.NoError(t, err4)
		assert.Equal(t, "Hello", string(res1))

		res2, err5 := ReadMessage(client)
		assert.NoError(t, err5)
		assert.Equal(t, "World", string(res2))
	})
	wg.Wait()
}
