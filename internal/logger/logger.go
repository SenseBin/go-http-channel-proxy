package logger

import (
	"log"
	"os"
)

// Logger 日志记录器
type Logger struct {
	level  int
	debugF *log.Logger
	infoF  *log.Logger
	warnF  *log.Logger
	errorF *log.Logger
}

const (
	LevelDebug = 0
	LevelInfo  = 1
	LevelWarn  = 2
	LevelError = 3
)

// New 创建日志记录器
func New(level string) *Logger {
	var logLevel int
	switch level {
	case "debug":
		logLevel = LevelDebug
	case "info":
		logLevel = LevelInfo
	case "warn":
		logLevel = LevelWarn
	case "error":
		logLevel = LevelError
	default:
		logLevel = LevelInfo
	}

	return &Logger{
		level:  logLevel,
		debugF: log.New(os.Stdout, "[DEBUG] ", log.Ldate|log.Ltime|log.Lshortfile),
		infoF:  log.New(os.Stdout, "[INFO] ", log.Ldate|log.Ltime),
		warnF:  log.New(os.Stdout, "[WARN] ", log.Ldate|log.Ltime),
		errorF: log.New(os.Stderr, "[ERROR] ", log.Ldate|log.Ltime|log.Lshortfile),
	}
}

// Debug 调试日志
func (l *Logger) Debug(v ...interface{}) {
	if l.level <= LevelDebug {
		l.debugF.Print(v...)
	}
}

// Debugf 调试日志 (格式化)
func (l *Logger) Debugf(format string, v ...interface{}) {
	if l.level <= LevelDebug {
		l.debugF.Printf(format, v...)
	}
}

// Info 信息日志
func (l *Logger) Info(v ...interface{}) {
	if l.level <= LevelInfo {
		l.infoF.Print(v...)
	}
}

// Infof 信息日志 (格式化)
func (l *Logger) Infof(format string, v ...interface{}) {
	if l.level <= LevelInfo {
		l.infoF.Printf(format, v...)
	}
}

// Warn 警告日志
func (l *Logger) Warn(v ...interface{}) {
	if l.level <= LevelWarn {
		l.warnF.Print(v...)
	}
}

// Warnf 警告日志 (格式化)
func (l *Logger) Warnf(format string, v ...interface{}) {
	if l.level <= LevelWarn {
		l.warnF.Printf(format, v...)
	}
}

// Error 错误日志
func (l *Logger) Error(v ...interface{}) {
	if l.level <= LevelError {
		l.errorF.Print(v...)
	}
}

// Errorf 错误日志 (格式化)
func (l *Logger) Errorf(format string, v ...interface{}) {
	if l.level <= LevelError {
		l.errorF.Printf(format, v...)
	}
}

// 全局日志实例
var globalLogger *Logger

// Init 初始化全局日志
func Init(level string) {
	globalLogger = New(level)
}

// Default 返回全局日志实例
func Default() *Logger {
	if globalLogger == nil {
		globalLogger = New("info")
	}
	return globalLogger
}
