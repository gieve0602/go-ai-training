package main

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"io"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestWriteMessage

// 要求：
// 1. 使用 bytes.Buffer 作为 io.Writer。
// 2. 调用 WriteMessage 写入 "Hello"。
// 3. 检查最终数据长度是否为 9 字节。
// 4. 检查前 4 字节是否为 00 00 00 05。
// 5. 检查后 5 字节是否为 "Hello"。

func TestWriteMessage(t *testing.T) {
	var writer bytes.Buffer
	data := []byte("Hello")

	err := WriteMessage(&writer, data)
	assert.NoError(t, err)
	writeData := writer.Bytes()
	assert.Equal(t, 9, len(writeData))
	assert.Equal(t, uint32(5), binary.BigEndian.Uint32(writeData[:4]))
	assert.Equal(t, "Hello", string(writeData[4:]))
}

// 3. 调用 ReadMessage。
// 4. 检查没有错误。
// 5. 检查返回的 Payload 是 "Hello"。

func TestReadMessage(t *testing.T) {
	data, err := hex.DecodeString("0000000548656C6C6F")
	assert.NoError(t, err)
	reader := bytes.NewReader(data)
	result, rErr := ReadMessage(reader)
	assert.NoError(t, rErr)
	assert.Equal(t, "Hello", string(result))
}

// TestReadMessageIncompleteHeader

// 要求：
// 1. 使用 bytes.NewReader([]byte{0x00, 0x00})。
// 2. 调用 ReadMessage。
// 3. 验证错误是 io.ErrUnexpectedEOF。
// 思考重点： 为什么这里返回的是 io.ErrUnexpectedEOF，而不是普通的 io.EOF？
func TestReadMessageIncompleteHeader(t *testing.T) {
	reader := bytes.NewReader([]byte{0x00, 0x00})
	_, err := ReadMessage(reader)
	assert.ErrorIs(t, err, io.ErrUnexpectedEOF)
}

// 00 00 00 05 48 65 6C
// 要求：
// 1. 构造上述输入数据。
// 2. 调用 ReadMessage。
// 3. 验证返回错误为 io.ErrUnexpectedEOF。
// 4. 验证返回的 Payload 是 nil。
func TestReadMessageIncompletePayload(t *testing.T) {
	payload, err := hex.DecodeString("0000000548656C")
	assert.NoError(t, err)
	reader := bytes.NewReader(payload)
	result, rErr := ReadMessage(reader)
	assert.ErrorIs(t, rErr, io.ErrUnexpectedEOF)
	assert.Nil(t, result)
}

// 请新增 TestReadMessageTooLarge。
// 构造一个 Header：
// header := make([]byte, HeaderSize)
// binary.BigEndian.PutUint32(header, MaxMessageSize+1)
// 要求：
// 1. 使用 bytes.NewReader(header)。
// 2. 调用 ReadMessage。
// 3. 验证返回错误为 ErrMessageSizeOutOfMax。
// 4. 验证返回 Payload 为 nil。

func TestReadMessageTooLarge(t *testing.T) {
	header := make([]byte, HeaderSize)
	binary.BigEndian.PutUint32(header, MaxMessageSize+1)
	reader := bytes.NewReader(header)
	result, err := ReadMessage(reader)
	assert.ErrorIs(t, err, ErrMessageSizeOutOfMax)
	assert.Nil(t, result)
}

// [00 00 00 05][Hello][00 00 00 05][World]
// 请新增 TestReadMultipleMessages。
// 要求：
// 1. 使用 bytes.Buffer。
// 2. 连续调用两次 WriteMessage，分别写入 "Hello" 和 "World"。
// 3. 使用 bytes.NewReader 读取 Buffer 中的数据。
// 4. 连续调用两次 ReadMessage。
// 5. 验证第一次得到 "Hello"，第二次得到 "World"。
// 6. 验证最后没有剩余字节。
func TestReadMultipleMessages(t *testing.T) {
	var writer bytes.Buffer
	err := WriteMessage(&writer, []byte("Hello"))
	assert.NoError(t, err)
	err2 := WriteMessage(&writer, []byte("World"))
	assert.NoError(t, err2)
	reader := bytes.NewReader(writer.Bytes())
	payload1, rErr1 := ReadMessage(reader)
	assert.NoError(t, rErr1)
	assert.Equal(t, "Hello", string(payload1))
	payload2, rErr2 := ReadMessage(reader)
	assert.NoError(t, rErr2)
	assert.Equal(t, "World", string(payload2))
	payload3, rErr3 := ReadMessage(reader)
	assert.ErrorIs(t, rErr3, io.EOF)
	assert.Nil(t, payload3)
}

// 实现它的 Write(p []byte) (int, error) 方法：
// - 每次最多只写入 2 个字节。
// - 使用内部 buf 保存写入的数据。
// - 返回实际写入的字节数和错误。
// 然后新增 TestWriteMessageWithShortWriter：
// 1. 使用 ShortWriter。
// 2. 调用 WriteMessage 写入 "Hello"。
// 3. 验证没有错误。
// 4. 验证最终写入的完整数据包含正确 Header 和 "Hello"。
type ShortWriter struct {
	buf bytes.Buffer
}

func (s *ShortWriter) Write(p []byte) (int, error) {
	if len(p) < 2 {
		return s.buf.Write(p)
	}
	return s.buf.Write(p[:2])
}

func TestWriteMessageWithShortWriter(t *testing.T) {
	s := &ShortWriter{}
	err := WriteMessage(s, []byte("Hello"))
	assert.NoError(t, err)
	assert.Equal(t, 9, s.buf.Len())
	assert.Equal(t, uint32(5), binary.BigEndian.Uint32(s.buf.Bytes()[:4]))
	result1, err1 := ReadMessage(&s.buf)
	assert.NoError(t, err1)
	assert.Equal(t, "Hello", string(result1))
}

func TestReadTimeout(t *testing.T) {
	client, server := net.Pipe()
	defer server.Close()
	defer client.Close()
	_, err := readWithTimeout(server, 100*time.Millisecond)
	assert.ErrorIs(t, err, ErrReadTimeout)
}

func TestReadTimeoutSuccess(t *testing.T) {
	var wg sync.WaitGroup
	client, server := net.Pipe()
	defer server.Close()
	defer client.Close()
	wg.Go(func() {
		_, err := client.Write([]byte("Hello"))
		assert.NoError(t, err)
	})
	result, err := readWithTimeout(server, 100*time.Millisecond)
	wg.Wait()
	assert.NoError(t, err)
	assert.Equal(t, "Hello", string(result))
}

func TestWriteTimeout(t *testing.T) {
	client, server := net.Pipe()
	defer server.Close()
	defer client.Close()
	err := writeWithTimeout(server, []byte("Hello World!"), 100*time.Millisecond)
	assert.ErrorIs(t, err, ErrWriteTimeout)
}

// 使用 net.Listen("tcp", "127.0.0.1:0") 创建监听器。
// 服务端 Accept 一个连接。
// 客户端发送 "Hello"。
// 客户端调用 CloseWrite()。
// 服务端读取请求，直到 io.EOF。
// 服务端返回 "World"。
// 客户端读取并验证 "World"。
func TestTCPHalfClose(t *testing.T) {
	var wg sync.WaitGroup
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	assert.NoError(t, err)
	defer listener.Close()
	wg.Go(func() {
		conn, err := listener.Accept()
		assert.NoError(t, err)
		defer conn.Close()
		data := make([]byte, 5)
		_, err1 := io.ReadFull(conn, data)
		assert.NoError(t, err1)
		_, err2 := conn.Read(data)
		assert.ErrorIs(t, err2, io.EOF)
		_, err3 := conn.Write([]byte("World"))
		assert.NoError(t, err3)
	})

	wg.Go(func() {
		client, err := net.Dial("tcp", listener.Addr().String())
		assert.NoError(t, err)
		defer client.Close()
		_, err2 := client.Write([]byte("Hello"))
		assert.NoError(t, err2)
		tcpConn := client.(*net.TCPConn)
		err3 := tcpConn.CloseWrite()
		assert.NoError(t, err3)
		data := make([]byte, 5)
		_, err4 := io.ReadFull(client, data)
		assert.NoError(t, err4)
		assert.Equal(t, "World", string(data))
	})
	wg.Wait()
}
