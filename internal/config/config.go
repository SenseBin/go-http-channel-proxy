package config

import (
	"strconv"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// LogLevel 日志级别
type LogLevel int

const (
	LogLevelDebug LogLevel = iota
	LogLevelInfo
	LogLevelWarn
	LogLevelError
)

// String 返回日志级别字符串
func (l LogLevel) String() string {
	switch l {
	case LogLevelDebug:
		return "debug"
	case LogLevelInfo:
		return "info"
	case LogLevelWarn:
		return "warn"
	case LogLevelError:
		return "error"
	default:
		return "info"
	}
}

// ParseLogLevel 解析日志级别
func ParseLogLevel(s string) LogLevel {
	switch s {
	case "debug":
		return LogLevelDebug
	case "info":
		return LogLevelInfo
	case "warn":
		return LogLevelWarn
	case "error":
		return LogLevelError
	default:
		return LogLevelInfo
	}
}

// Config 全局配置
type Config struct {
	Listen       []string     // 监听地址列表
	LogLevel     LogLevel     // 日志级别
	MySQL        MySQLConfig  // MySQL 配置
	AuthCacheTTL int          // 鉴权缓存 TTL (秒)
	Proxy        ProxyConfig  // 代理配置
}

// MySQLConfig MySQL 配置
type MySQLConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	Database        string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime int // 秒
}

// ProxyConfig 代理配置
type ProxyConfig struct {
	BufferSize int // 透传缓冲区大小 (字节)
}

// Load 加载配置
func Load(path string) (*Config, error) {
	viper.SetConfigFile(path)
	viper.SetConfigType("yaml")

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	cfg := &Config{
		LogLevel: ParseLogLevel(viper.GetString("log_level")),
		MySQL: MySQLConfig{
			Host:            viper.GetString("mysql.host"),
			Port:            viper.GetInt("mysql.port"),
			User:            viper.GetString("mysql.user"),
			Password:        viper.GetString("mysql.password"),
			Database:        viper.GetString("mysql.database"),
			MaxOpenConns:    viper.GetInt("mysql.max_open_conns"),
			MaxIdleConns:    viper.GetInt("mysql.max_idle_conns"),
			ConnMaxLifetime: viper.GetInt("mysql.conn_max_lifetime"),
		},
		AuthCacheTTL: viper.GetInt("auth_cache_ttl"),
		Proxy: ProxyConfig{
			BufferSize: parseBufferSize(viper.GetString("proxy.buffer_size")),
		},
	}

	// 解析 listen 地址，支持单值或数组
	cfg.Listen = parseListenAddresses()

	// 设置默认值
	if cfg.AuthCacheTTL == 0 {
		cfg.AuthCacheTTL = 60
	}
	if cfg.MySQL.MaxOpenConns == 0 {
		cfg.MySQL.MaxOpenConns = 25
	}
	if cfg.MySQL.MaxIdleConns == 0 {
		cfg.MySQL.MaxIdleConns = 5
	}
	if cfg.MySQL.ConnMaxLifetime == 0 {
		cfg.MySQL.ConnMaxLifetime = 300
	}
	if cfg.Proxy.BufferSize == 0 {
		cfg.Proxy.BufferSize = 32 * 1024 // 默认 32KB
	}
	if len(cfg.Listen) == 0 {
		cfg.Listen = []string{":8080"} // 默认监听 8080
	}

	return cfg, nil
}

// GetConnMaxLifetime 返回连接最大生命周期
func (c *MySQLConfig) GetConnMaxLifetime() time.Duration {
	return time.Duration(c.ConnMaxLifetime) * time.Second
}

// parseListenAddresses 解析 listen 配置，支持单值或数组
func parseListenAddresses() []string {
	// 尝试获取数组
	if addrs := viper.GetStringSlice("listen"); len(addrs) > 0 {
		result := make([]string, 0, len(addrs))
		for _, addr := range addrs {
			addr = strings.TrimSpace(addr)
			if addr != "" {
				result = append(result, addr)
			}
		}
		return result
	}

	// 尝试获取单个值
	if addr := viper.GetString("listen"); addr != "" {
		return []string{strings.TrimSpace(addr)}
	}

	return nil
}

// parseBufferSize 解析缓冲区大小，支持 kb, mb 单位
// 例如: "32kb", "1mb", "65536"
func parseBufferSize(s string) int {
	if s == "" {
		return 0
	}

	s = strings.ToLower(strings.TrimSpace(s))

	// 去除空格
	s = strings.ReplaceAll(s, " ", "")

	// 尝试直接解析为数字
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}

	// 解析带单位的值
	var numStr string
	var unit string

	// 分离数字和单位
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' || s[i] == '.' {
			numStr += string(s[i])
		} else {
			unit = s[i:]
			break
		}
	}

	if numStr == "" {
		return 0
	}

	num, err := strconv.ParseFloat(numStr, 64)
	if err != nil {
		return 0
	}

	switch strings.ToLower(unit) {
	case "kb", "k":
		return int(num * 1024)
	case "mb", "m":
		return int(num * 1024 * 1024)
	case "gb", "g":
		return int(num * 1024 * 1024 * 1024)
	case "b", "":
		return int(num)
	default:
		return 0
	}
}

// ParseBufferSizeString 解析缓冲区大小字符串（公共方法）
func ParseBufferSizeString(s string) int {
	return parseBufferSize(s)
}
