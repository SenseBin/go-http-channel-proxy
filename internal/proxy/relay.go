package proxy

import (
	"io"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

// DefaultBufferSize 默认透传缓冲区大小 (32KB)
const DefaultBufferSize = 32 * 1024

// relay 双向数据透传
// 使用 io.CopyBuffer 利用系统级优化并支持 TCP 背压
func relay(client, target net.Conn, bufferSize int) {
	if bufferSize <= 0 {
		bufferSize = DefaultBufferSize
	}

	buf := make([]byte, bufferSize)
	var wg sync.WaitGroup
	var totalBytes int64

	// client -> target
	wg.Add(1)
	go func() {
		defer wg.Done()
		n, _ := io.CopyBuffer(target, client, buf)
		atomic.AddInt64(&totalBytes, n)
	}()

	// target -> client
	wg.Add(1)
	go func() {
		defer wg.Done()
		n, _ := io.CopyBuffer(client, target, buf)
		atomic.AddInt64(&totalBytes, n)
	}()

	// 设置连接超时
	client.SetDeadline(time.Now().Add(5 * time.Second))
	target.SetDeadline(time.Now().Add(5 * time.Second))

	wg.Wait()

	// 记录传输总量（仅在需要时启用）
	// log.Printf("[DEBUG] relay completed, total bytes: %d", totalBytes)
}
