# go-http-channel-proxy

高性能 HTTPS CONNECT 代理网关，支持 Basic 认证和 MySQL 用户管理。

**[English Version](./README.md)**

## 特性

- ✅ HTTP CONNECT 代理协议
- ✅ Proxy-Authorization: Basic 认证
- ✅ MySQL 用户存储（原生 database/sql）
- ✅ 内存缓存鉴权（TTL 1 分钟）
- ✅ SingleFlight 请求合并（防止缓存击穿）
- ✅ MySQL 连接池 + 自动重连
- ✅ 域名解析支持
- ✅ io.CopyBuffer 双向透传（支持 TCP 背压）
- ✅ Goroutine 并发处理
- ✅ 可配置日志级别
- ✅ 时间段访问控制（valid_start / valid_end）
- ✅ 适合 512MB 内存 VPS

## 快速开始

### 1. 创建数据库表

```bash
mysql -u root -p your_database < sql/init.sql
```

### 2. 修改配置

编辑 `config.yaml`:

```yaml
# 监听地址
listen: ":8080"

# 日志级别: debug, info, warn, error
log_level: "info"

# MySQL 数据库配置
mysql:
  host: "127.0.0.1"
  port: 3306
  user: "proxy_user"
  password: "your_password"
  database: "proxy_db"
  # 连接池配置
  max_open_conns: 25
  max_idle_conns: 5
  conn_max_lifetime: 300  # 秒

# 鉴权缓存配置
auth_cache_ttl: 60  # 缓存 TTL (秒)
```

### 3. 编译

```bash
# 下载依赖
go mod tidy

# 本地编译
go build -o proxy ./cmd/main.go

# 交叉编译 Linux AMD64 静态二进制
chmod +x build.sh
./build.sh
```

### 4. 运行

```bash
./proxy -c config.yaml
```

## 使用示例

### curl 测试

```bash
# 设置代理
export https_proxy="http://admin:admin123@127.0.0.1:8080"
export http_proxy="http://admin:admin123@127.0.0.1:8080"

# 测试连接
curl -v https://www.google.com
```

### 浏览器配置

在浏览器或系统代理设置中配置：

- 类型：HTTP/HTTPS 代理
- 地址：`127.0.0.1`
- 端口：`8080`
- 用户名：`admin`
- 密码：`admin123`

## 数据库表结构

```sql
CREATE TABLE IF NOT EXISTS `T_PROXY_USER` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `username` VARCHAR(64) NOT NULL COMMENT '用户名',
    `password` VARCHAR(128) NOT NULL COMMENT '密码 (bcrypt 哈希)',
    `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态: 1=启用 0=禁用',
    `valid_start` DATETIME NOT NULL DEFAULT '2026-01-01 00:00:00' COMMENT '可用起始时间',
    `valid_end` DATETIME NULL COMMENT '可用截止时间, NULL=无限期',
    `created_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_username` (`username`),
    KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='代理用户表';
```

## 密码生成

使用 `htpasswd` 生成 bcrypt 密码哈希：

```bash
# 安装 htpasswd (Linux)
apt install apache2-utils

# 生成密码
htpasswd -nbBC 10 admin admin123
```

## 时间段访问控制

`valid_start` 字段默认为 `2026-01-01 00:00:00`。`valid_end` 字段可以是：
- `NULL`：用户无期限使用
- 具体时间：用户只能在该时间前使用

示例 - 设置用户过期时间：
```sql
-- 用户在 2026-12-31 23:59:59 过期
UPDATE T_PROXY_USER SET valid_end = '2026-12-31 23:59:59' WHERE username = 'test';

-- 用户无期限使用
UPDATE T_PROXY_USER SET valid_end = NULL WHERE username = 'admin';
```

## 日志级别

| 级别 | 说明 |
|------|------|
| debug | 详细调试信息 |
| info | 一般信息（默认） |
| warn | 警告信息 |
| error | 错误信息 |

生产环境建议使用 `warn` 或 `error` 级别以减少日志输出。

## 性能调优

### 连接池配置

根据 VPS 内存调整 `config.yaml`:

```yaml
mysql:
  max_open_conns: 25   # 最大打开连接数
  max_idle_conns: 5    # 最大空闲连接数
  conn_max_lifetime: 300
```

### 缓存 TTL

```yaml
auth_cache_ttl: 60  # 鉴权缓存 TTL（秒）
```

### 代理缓冲区大小

```yaml
proxy:
  buffer_size: "32kb"  # 中继缓冲区大小，支持: 32kb, 1mb, 65536
```

## 与 OpenResty 配合

推荐架构：

```
Client -> OpenResty (SSL Termination) -> Go Proxy -> Target
```

OpenResty 配置示例：

```nginx
server {
    listen 443 ssl;
    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;
    
    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_connect;
        proxy_set_header Host $host;
    }
}
```

## 错误码

| 错误码 | 说明 |
|--------|------|
| 407 | 需要代理认证 |
| 403 | 用户已禁用或过期 |
| 400 | 请求格式错误 |
| 502 | 目标服务器连接失败 |

## 注意事项

1. 密码以 bcrypt 哈希存储在 MySQL 中
2. 高频透传阶段不打印日志，适合生产环境
3. 50-100 连接内存占用约 20-30MB

## License

MIT
