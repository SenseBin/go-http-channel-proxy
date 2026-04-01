-- HTTPS CONNECT Proxy Gateway - Database Schema
-- 创建用户表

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

-- 插入测试用户 (密码: admin123)
-- bcrypt 哈希值对应 "admin123"
INSERT INTO `T_PROXY_USER` (`username`, `password`, `status`, `valid_start`, `valid_end`) VALUES
    ('admin', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZRGdjGj/n3.Q7p4GzZxL.3aOvOKuC', 1, '2026-01-01 00:00:00', NULL),
    ('test', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZRGdjGj/n3.Q7p4GzZxL.3aOvOKuC', 1, '2026-01-01 00:00:00', NULL);
