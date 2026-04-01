package db

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"github.com/SenseBin/go-http-channel-proxy/internal/config"
	"github.com/SenseBin/go-http-channel-proxy/internal/logger"
)

// MySQL DB 包装器
type MySQL struct {
	db  *sql.DB
	cfg *config.MySQLConfig
	log *logger.Logger
}

// NewMySQL 创建 MySQL 连接
func NewMySQL(cfg *config.MySQLConfig) (*MySQL, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Database)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("open mysql failed: %w", err)
	}

	// 配置连接池
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.GetConnMaxLifetime())

	// 验证连接
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("ping mysql failed: %w", err)
	}

	mysql := &MySQL{
		db:  db,
		cfg: cfg,
		log: logger.Default(),
	}

	// 启动连接健康检查
	go mysql.healthCheck()

	return mysql, nil
}

// DB 返回底层 *sql.DB
func (m *MySQL) DB() *sql.DB {
	return m.db
}

// healthCheck 定时检查连接并自动重连
func (m *MySQL) healthCheck() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		if err := m.db.Ping(); err != nil {
			m.log.Warnf("mysql ping failed, reconnecting: %v", err)
			m.reconnect()
		}
	}
}

// reconnect 尝试重连
func (m *MySQL) reconnect() {
	maxRetries := 3
	for i := 0; i < maxRetries; i++ {
		// 关闭旧连接
		m.db.Close()

		dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			m.cfg.User, m.cfg.Password, m.cfg.Host, m.cfg.Port, m.cfg.Database)

		db, err := sql.Open("mysql", dsn)
		if err != nil {
			m.log.Warnf("mysql reconnect attempt %d failed: %v", i+1, err)
			time.Sleep(time.Duration(i+1) * time.Second)
			continue
		}

		db.SetMaxOpenConns(m.cfg.MaxOpenConns)
		db.SetMaxIdleConns(m.cfg.MaxIdleConns)
		db.SetConnMaxLifetime(m.cfg.GetConnMaxLifetime())

		if err := db.Ping(); err != nil {
			m.log.Warnf("mysql reconnect attempt %d ping failed: %v", i+1, err)
			db.Close()
			time.Sleep(time.Duration(i+1) * time.Second)
			continue
		}

		m.db = db
		m.log.Info("mysql reconnected successfully")
		return
	}

	m.log.Error("mysql reconnect failed after all retries")
}

// Close 关闭连接
func (m *MySQL) Close() error {
	return m.db.Close()
}
