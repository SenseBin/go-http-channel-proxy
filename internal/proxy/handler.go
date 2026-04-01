package proxy

import (
	"bufio"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/SenseBin/go-http-channel-proxy/internal/auth"
	"golang.org/x/crypto/bcrypt"
)

const (
	// ProxyAuthHeader Proxy-Authorization 头
	ProxyAuthHeader = "Proxy-Authorization"
	// ProxyAuthScheme Basic 认证方案
	ProxyAuthScheme = "Basic"
)

// Handler CONNECT 请求处理器
type Handler struct {
	authCache   *auth.AuthCache
	bufferSize  int
}

// NewHandler 创建处理器
func NewHandler(authCache *auth.AuthCache, bufferSize int) *Handler {
	if bufferSize <= 0 {
		bufferSize = DefaultBufferSize
	}
	return &Handler{
		authCache:  authCache,
		bufferSize: bufferSize,
	}
}

// Handle 处理连接
func (h *Handler) Handle(conn net.Conn) {
	defer conn.Close()

	// 设置读取超时
	conn.SetReadDeadline(time.Now().Add(30 * time.Second))

	// 读取请求行
	req, err := http.ReadRequest(bufio.NewReader(conn))
	if err != nil {
		return
	}
	defer req.Body.Close()

	// 只处理 CONNECT 方法
	if req.Method != http.MethodConnect {
		h.sendError(conn, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// 解析目标地址
	host := req.URL.Host
	if host == "" {
		host = req.Host
	}
	if host == "" {
		h.sendError(conn, http.StatusBadRequest, "Bad request")
		return
	}

	// 验证认证
	if err := h.authenticate(conn, req); err != nil {
		return
	}

	// 连接目标服务器（支持域名解析）
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	target, err := h.dialTarget(ctx, host)
	if err != nil {
		h.sendError(conn, http.StatusBadGateway, "Gateway timeout")
		return
	}
	defer target.Close()

	// 发送 200 Connection Established
	conn.SetDeadline(time.Time{})
	if _, err := conn.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n")); err != nil {
		return
	}

	// 双向透传
	relay(conn, target, h.bufferSize)
}

// authenticate 验证 Proxy-Authorization
func (h *Handler) authenticate(conn net.Conn, req *http.Request) error {
	authHeader := req.Header.Get(ProxyAuthHeader)
	if authHeader == "" {
		h.sendProxyAuthRequired(conn)
		return errors.New("missing auth header")
	}

	if !strings.HasPrefix(authHeader, ProxyAuthScheme+" ") {
		h.sendProxyAuthRequired(conn)
		return errors.New("unsupported auth scheme")
	}

	// 解码 Basic 认证
	encoded := strings.TrimPrefix(authHeader, ProxyAuthScheme+" ")
	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		h.sendProxyAuthRequired(conn)
		return errors.New("invalid auth encoding")
	}

	parts := strings.SplitN(string(decoded), ":", 2)
	if len(parts) != 2 {
		h.sendProxyAuthRequired(conn)
		return errors.New("invalid auth format")
	}

	username, password := parts[0], parts[1]

	// 查询用户（带缓存）
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	user, err := h.authCache.GetUser(ctx, username)
	if err != nil {
		h.sendProxyAuthRequired(conn)
		return errors.New("auth failed")
	}

	// 检查用户状态
	if user.Status != 1 {
		h.sendError(conn, http.StatusForbidden, "User disabled")
		return errors.New("user disabled")
	}

	// 检查用户有效时间
	if !auth.IsUserValid(user) {
		h.sendError(conn, http.StatusForbidden, "User expired")
		return errors.New("user expired")
	}

	// 验证密码 (bcrypt)
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		h.sendProxyAuthRequired(conn)
		return errors.New("invalid password")
	}

	return nil
}

// dialTarget 连接目标服务器
func (h *Handler) dialTarget(ctx context.Context, host string) (net.Conn, error) {
	return (&net.Dialer{
		Timeout:   10 * time.Second,
		KeepAlive: 30 * time.Second,
	}).DialContext(ctx, "tcp", host)
}

// sendProxyAuthRequired 发送 407 响应
func (h *Handler) sendProxyAuthRequired(conn net.Conn) {
	conn.SetDeadline(time.Now().Add(5 * time.Second))
	resp := &http.Response{
		StatusCode: http.StatusProxyAuthRequired,
		ProtoMajor: 1,
		ProtoMinor: 1,
		Header:     http.Header{},
	}
	resp.Header.Set("Proxy-Authenticate", ProxyAuthScheme)
	resp.Write(conn)
}

// sendError 发送错误响应
func (h *Handler) sendError(conn net.Conn, code int, msg string) {
	conn.SetDeadline(time.Now().Add(5 * time.Second))
	resp := &http.Response{
		StatusCode:    code,
		ProtoMajor:    1,
		ProtoMinor:    1,
		Body:          io.NopCloser(strings.NewReader(msg)),
		ContentLength: int64(len(msg)),
	}
	resp.Header.Set("Content-Type", "text/plain")
	resp.Write(conn)
}
