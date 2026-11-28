package main

import (
	"encoding/binary"
	"errors"
	"io"
	"net"
	"time"
)

const (
	HeaderSize     = 4
	MaxMessageSize = 1 << 20
)

var ErrMessageSizeOutOfMax = errors.New("message size out of max limit")

func writerFull(w io.Writer, data []byte) error {
	for len(data) > 0 {
		n, err := w.Write(data)
		data = data[n:]
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
	}
	return nil
}

func WriteMessage(w io.Writer, data []byte) error {
	if len(data) > MaxMessageSize {
		return ErrMessageSizeOutOfMax
	}
	header := make([]byte, 4)
	binary.BigEndian.PutUint32(header, uint32(len(data)))
	if err := writerFull(w, header); err != nil {
		return err
	}
	return writerFull(w, data)
}

// 1. 创建一个 4 字节 Header。
// 2. 使用 io.ReadFull 读取完整 Header。
// 3. 使用 binary.BigEndian.Uint32 解析长度。
// 4. 检查长度是否超过 MaxMessageSize。
// 5. 分配 Payload 缓冲区。
// 6. 使用 io.ReadFull 读取完整 Payload。
// 7. 返回 Payload 和错误。
// 特别注意两个问题：
// - 必须先检查长度，再分配内存，避免恶意长度导致内存耗尽。
// - io.ReadFull 读取不完整时，可能返回 io.ErrUnexpectedEOF；如果一个字节都没读到就遇到 EOF，则可能返回 io.EOF。

func ReadMessage(r io.Reader) ([]byte, error) {
	header := make([]byte, 4)
	_, err := io.ReadFull(r, header)
	if err != nil {
		return nil, err
	}

	payloadSize := binary.BigEndian.Uint32(header)
	if payloadSize > MaxMessageSize {
		return nil, ErrMessageSizeOutOfMax
	}
	payload := make([]byte, payloadSize)
	if _, err := io.ReadFull(r, payload); err != nil {
		return nil, err
	}
	return payload, nil
}

// 要求：
// 1. 设置 ReadDeadline。
// 2. 使用 Read 读取数据。
// 3. 如果超时，返回可识别的超时错误。
// 4. 如果发生其他错误，原样返回。
// 5. 成功读取时返回实际读取的数据，而不是整个缓冲区。

var ErrReadTimeout = errors.New("connection read data timeout")

func readWithTimeout(conn net.Conn, timeout time.Duration) ([]byte, error) {
	var netErr net.Error
	conErr := conn.SetReadDeadline(time.Now().Add(timeout))
	defer conn.SetReadDeadline(time.Time{})
	if conErr != nil {
		return nil, conErr
	}
	data := make([]byte, 1024)
	n, err := conn.Read(data)

	if errors.As(err, &netErr) && netErr.Timeout() {
		return nil, ErrReadTimeout
	}
	if err != nil {
		return nil, err
	}
	return data[:n], nil
}

var ErrWriteTimeout = errors.New("connection write data timeout")

func writeWithTimeout(conn net.Conn, data []byte, timeout time.Duration) error {
	var netErr net.Error
	if err := conn.SetWriteDeadline(time.Now().Add(timeout)); err != nil {
		return err
	}
	defer conn.SetWriteDeadline(time.Time{})

	n, err := conn.Write(data)
	if errors.As(err, &netErr) && netErr.Timeout() {
		return ErrWriteTimeout
	}
	if err != nil {
		return err
	}
	if n != len(data) {
		return io.ErrShortWrite
	}
	return nil
}
