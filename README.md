# go-http-channel-proxy

High-performance HTTPS CONNECT proxy gateway with Basic authentication and MySQL user management.

**[中文版](./README_zh.md)**

## Features

- ✅ HTTP CONNECT proxy protocol
- ✅ Proxy-Authorization: Basic authentication
- ✅ MySQL user storage (native database/sql)
- ✅ In-memory auth cache (1 minute TTL)
- ✅ SingleFlight request coalescing (prevents cache stampede)
- ✅ MySQL connection pool + auto-reconnect
- ✅ DNS resolution support
- ✅ io.CopyBuffer bidirectional relay (TCP backpressure support)
- ✅ Goroutine-based concurrency
- ✅ Configurable log levels
- ✅ Time-based access control (valid_start / valid_end)
- ✅ Suitable for 512MB memory VPS

## Quick Start

### 1. Create Database Table

```bash
mysql -u root -p your_database < sql/init.sql
```

### 2. Modify Configuration

Edit `config.yaml`:

```yaml
# Listen address
listen: ":8080"

# Log level: debug, info, warn, error
log_level: "info"

# MySQL database configuration
mysql:
  host: "127.0.0.1"
  port: 3306
  user: "proxy_user"
  password: "your_password"
  database: "proxy_db"
  # Connection pool config
  max_open_conns: 25
  max_idle_conns: 5
  conn_max_lifetime: 300  # seconds

# Auth cache configuration
auth_cache_ttl: 60  # Cache TTL (seconds)
```

### 3. Build

```bash
# Download dependencies
go mod tidy

# Local build
go build -o proxy ./cmd/main.go

# Cross-compile Linux AMD64 static binary
chmod +x build.sh
./build.sh
```

### 4. Run

```bash
./proxy -c config.yaml
```

## Usage Examples

### curl Test

```bash
# Set proxy
export https_proxy="http://admin:admin123@127.0.0.1:8080"
export http_proxy="http://admin:admin123@127.0.0.1:8080"

# Test connection
curl -v https://www.google.com
```

### Browser Configuration

Configure in browser or system proxy settings:

- Type: HTTP/HTTPS proxy
- Address: `127.0.0.1`
- Port: `8080`
- Username: `admin`
- Password: `admin123`

## Database Schema

```sql
CREATE TABLE IF NOT EXISTS `T_PROXY_USER` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `username` VARCHAR(64) NOT NULL COMMENT 'Username',
    `password` VARCHAR(128) NOT NULL COMMENT 'Password (bcrypt hash)',
    `status` TINYINT NOT NULL DEFAULT 1 COMMENT 'Status: 1=enabled 0=disabled',
    `valid_start` DATETIME NOT NULL DEFAULT '2026-01-01 00:00:00' COMMENT 'Valid start time',
    `valid_end` DATETIME NULL COMMENT 'Valid end time, NULL=unlimited',
    `created_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_username` (`username`),
    KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='Proxy user table';
```

## Password Generation

Generate bcrypt password hash using `htpasswd`:

```bash
# Install htpasswd (Linux)
apt install apache2-utils

# Generate password
htpasswd -nbBC 10 admin admin123
```

## Time-Based Access Control

The `valid_start` field defaults to `2026-01-01 00:00:00`. The `valid_end` field can be:
- `NULL`: User has unlimited access
- A specific datetime: User can only access until that time

Example - Set expiration for a user:
```sql
-- User expires at 2026-12-31 23:59:59
UPDATE T_PROXY_USER SET valid_end = '2026-12-31 23:59:59' WHERE username = 'test';

-- User has unlimited access
UPDATE T_PROXY_USER SET valid_end = NULL WHERE username = 'admin';
```

## Log Levels

| Level | Description |
|-------|-------------|
| debug | Detailed debug information |
| info | General information (default) |
| warn | Warning messages |
| error | Error messages |

For production, it is recommended to use `warn` or `error` level to reduce log output.

## Performance Tuning

### Connection Pool Configuration

Adjust in `config.yaml` based on VPS memory:

```yaml
mysql:
  max_open_conns: 25   # Max open connections
  max_idle_conns: 5    # Max idle connections
  conn_max_lifetime: 300
```

### Cache TTL

```yaml
auth_cache_ttl: 60  # Auth cache TTL (seconds)
```

### Proxy Buffer Size

```yaml
proxy:
  buffer_size: "32kb"  # Relay buffer size, support: 32kb, 1mb, 65536
```

## Integration with OpenResty

Recommended architecture:

```
Client -> OpenResty (SSL Termination) -> Go Proxy -> Target
```

OpenResty configuration example:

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

## Error Codes

| Code | Description |
|------|-------------|
| 407 | Proxy authentication required |
| 403 | User disabled or expired |
| 400 | Bad request |
| 502 | Bad gateway (target connection failed) |

## Notes

1. Passwords are stored as bcrypt hashes in MySQL
2. High-frequency relay stage does not print logs, suitable for production
3. Memory usage ~20-30MB for 50-100 connections

## License

MIT
