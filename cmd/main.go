package main

import (
	"context"
	"flag"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/SenseBin/go-http-channel-proxy/internal/auth"
	"github.com/SenseBin/go-http-channel-proxy/internal/config"
	"github.com/SenseBin/go-http-channel-proxy/internal/db"
	"github.com/SenseBin/go-http-channel-proxy/internal/logger"
	"github.com/SenseBin/go-http-channel-proxy/internal/proxy"
)

var (
	configPath = flag.String("c", "config.yaml", "config file path")
)

func main() {
	flag.Parse()

	// 加载配置
	cfg, err := config.Load(*configPath)
	if err != nil {
		panic("load config failed: " + err.Error())
	}

	// 初始化日志
	logger.Init(cfg.LogLevel.String())
	log := logger.Default()

	log.Infof("config loaded: listen=%v, log_level=%s, auth_cache_ttl=%d, buffer_size=%d",
		cfg.Listen, cfg.LogLevel.String(), cfg.AuthCacheTTL, cfg.Proxy.BufferSize)

	// 初始化 MySQL
	mysql, err := db.NewMySQL(&cfg.MySQL)
	if err != nil {
		log.Errorf("connect mysql failed: %v", err)
		os.Exit(1)
	}
	defer mysql.Close()
	log.Info("mysql connected")

	// 初始化鉴权缓存
	authCache := auth.NewAuthCache(mysql.DB(), cfg.AuthCacheTTL)
	log.Infof("auth cache initialized, ttl=%ds", cfg.AuthCacheTTL)

	// 创建处理器
	handler := proxy.NewHandler(authCache, cfg.Proxy.BufferSize)

	// 监听所有地址
	var listeners []net.Listener

	for _, addr := range cfg.Listen {
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			log.Errorf("listen %s failed: %v", addr, err)
			continue
		}
		listeners = append(listeners, ln)
		log.Infof("proxy listening on %s", addr)
	}

	if len(listeners) == 0 {
		log.Error("no listen address available")
		os.Exit(1)
	}

	// 优雅关闭
	go gracefulShutdown(listeners, log)

	// 接受连接 (所有监听器)
	go acceptConnections(listeners, handler, log)

	// 等待信号
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
}

// acceptConnections 接受所有监听器的连接
func acceptConnections(listeners []net.Listener, handler *proxy.Handler, log *logger.Logger) {
	var wg sync.WaitGroup

	for _, ln := range listeners {
		wg.Add(1)
		go func(listener net.Listener) {
			defer wg.Done()
			for {
				conn, err := listener.Accept()
				if err != nil {
					if ne, ok := err.(net.Error); ok && ne.Temporary() {
						time.Sleep(100 * time.Millisecond)
						continue
					}
					return
				}
				// 每个连接一个 goroutine
				go handler.Handle(conn)
			}
		}(ln)
	}

	wg.Wait()
}

// gracefulShutdown 优雅关闭
func gracefulShutdown(listeners []net.Listener, log *logger.Logger) {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	log.Info("shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	for _, ln := range listeners {
		if err := ln.Close(); err != nil {
			log.Warnf("close listener error: %v", err)
		}
	}

	<-ctx.Done()
	log.Info("shutdown complete")
}
