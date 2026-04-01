package auth

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
	"golang.org/x/sync/singleflight"
)

// User 用户信息
type User struct {
	ID         int64
	Username   string
	Password   string // bcrypt 哈希
	Status     int
	ValidStart time.Time // 可用起始时间
	ValidEnd   *time.Time // 可用截止时间, nil=无限期
}

// CacheEntry 缓存条目
type CacheEntry struct {
	User      *User
	ExpiredAt time.Time
}

// AuthCache 鉴权缓存
type AuthCache struct {
	mu      sync.RWMutex
	entries map[string]*CacheEntry
	ttl     time.Duration
	sfGroup singleflight.Group
	db      *sql.DB
}

// NewAuthCache 创建鉴权缓存
func NewAuthCache(db *sql.DB, ttlSeconds int) *AuthCache {
	return &AuthCache{
		entries: make(map[string]*CacheEntry),
		ttl:     time.Duration(ttlSeconds) * time.Second,
		db:      db,
	}
}

// GetUser 获取用户信息（带缓存和 SingleFlight）
func (c *AuthCache) GetUser(ctx context.Context, username string) (*User, error) {
	// 1. 先从缓存读取
	c.mu.RLock()
	entry, ok := c.entries[username]
	if ok && time.Now().Before(entry.ExpiredAt) {
		user := entry.User
		c.mu.RUnlock()
		return user, nil
	}
	c.mu.RUnlock()

	// 2. 缓存未命中，使用 SingleFlight 防止击穿
	key := "user:" + username
	result, err, _ := c.sfGroup.Do(key, func() (interface{}, error) {
		return c.fetchAndCache(ctx, username)
	})

	if err != nil {
		return nil, err
	}

	return result.(*User), nil
}

// fetchAndCache 从数据库获取并缓存
func (c *AuthCache) fetchAndCache(ctx context.Context, username string) (*User, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// 双重检查
	if entry, ok := c.entries[username]; ok && time.Now().Before(entry.ExpiredAt) {
		return entry.User, nil
	}

	// 从数据库查询
	user, err := c.queryUser(ctx, username)
	if err != nil {
		return nil, err
	}

	// 更新缓存
	c.entries[username] = &CacheEntry{
		User:      user,
		ExpiredAt: time.Now().Add(c.ttl),
	}

	// 清理过期条目
	c.cleanupIfNeeded()

	return user, nil
}

// queryUser 从数据库查询用户
func (c *AuthCache) queryUser(ctx context.Context, username string) (*User, error) {
	query := `SELECT id, username, password, status, valid_start, valid_end 
              FROM T_PROXY_USER WHERE username = ? LIMIT 1`

	var user User
	var validEnd sql.NullTime
	err := c.db.QueryRowContext(ctx, query, username).Scan(
		&user.ID, &user.Username, &user.Password,
		&user.Status, &user.ValidStart, &validEnd,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	if validEnd.Valid {
		user.ValidEnd = &validEnd.Time
	}

	return &user, nil
}

// cleanupIfNeeded 清理过期缓存
func (c *AuthCache) cleanupIfNeeded() {
	if len(c.entries) > 1000 {
		now := time.Now()
		for username, entry := range c.entries {
			if now.After(entry.ExpiredAt) {
				delete(c.entries, username)
			}
		}
	}
}

// ValidatePassword 验证密码 (bcrypt)
func (c *AuthCache) ValidatePassword(user *User, password string) bool {
	return bcryptVerify(password, user.Password)
}

// bcryptVerify 验证 bcrypt 密码
func bcryptVerify(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// IsUserValid 检查用户是否在有效期内
func IsUserValid(user *User) bool {
	now := time.Now()

	// 检查是否在起始时间之后
	if now.Before(user.ValidStart) {
		return false
	}

	// 检查是否在截止时间之前
	if user.ValidEnd != nil && now.After(*user.ValidEnd) {
		return false
	}

	return true
}
