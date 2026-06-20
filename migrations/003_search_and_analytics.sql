-- SearchX 数据库初始化脚本 - 搜索与分析模块
-- 003_search_and_analytics.sql

USE searchx;

-- ============================================================
-- 搜索模块
-- ============================================================

CREATE TABLE IF NOT EXISTS search_histories (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT UNSIGNED,
    session_id VARCHAR(36),
    query VARCHAR(500) NOT NULL COMMENT '搜索词',
    filters JSON COMMENT '过滤条件',
    result_count INT UNSIGNED NOT NULL DEFAULT 0,
    click_count INT UNSIGNED NOT NULL DEFAULT 0,
    search_type VARCHAR(20) NOT NULL DEFAULT 'fulltext' COMMENT 'fulltext/vector/hybrid',
    source VARCHAR(50) NOT NULL DEFAULT 'web' COMMENT 'web/api/mobile',
    ip_address VARCHAR(45),
    duration INT UNSIGNED COMMENT '搜索耗时(毫秒)',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_user_id (user_id),
    INDEX idx_query (query(191)),
    INDEX idx_created_at (created_at),
    INDEX idx_search_type (search_type),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='搜索历史表';

CREATE TABLE IF NOT EXISTS search_clicks (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    search_history_id BIGINT UNSIGNED NOT NULL,
    content_id BIGINT UNSIGNED NOT NULL,
    user_id BIGINT UNSIGNED,
    position INT UNSIGNED NOT NULL COMMENT '结果位置',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_search_history_id (search_history_id),
    INDEX idx_content_id (content_id),
    FOREIGN KEY (search_history_id) REFERENCES search_histories(id) ON DELETE CASCADE,
    FOREIGN KEY (content_id) REFERENCES contents(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='搜索点击表';

CREATE TABLE IF NOT EXISTS search_suggestions (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    keyword VARCHAR(200) NOT NULL COMMENT '关键词',
    suggestion VARCHAR(200) NOT NULL COMMENT '建议词',
    score FLOAT NOT NULL DEFAULT 0 COMMENT '分数',
    hit_count BIGINT UNSIGNED NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_keyword_suggestion (keyword, suggestion),
    INDEX idx_keyword (keyword(191)),
    INDEX idx_score (score)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='搜索建议表';

CREATE TABLE IF NOT EXISTS hot_keywords (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    keyword VARCHAR(200) NOT NULL UNIQUE COMMENT '热词',
    search_count BIGINT UNSIGNED NOT NULL DEFAULT 0,
    trend_score FLOAT NOT NULL DEFAULT 0,
    period VARCHAR(20) NOT NULL DEFAULT 'daily' COMMENT '周期: daily/weekly/monthly',
    date_key DATE NOT NULL COMMENT '日期',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_keyword_period_date (keyword(191), period, date_key),
    INDEX idx_period_date (period, date_key),
    INDEX idx_trend_score (trend_score)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='热词表';

-- ============================================================
-- 爬虫模块
-- ============================================================

CREATE TABLE IF NOT EXISTS crawl_tasks (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    uuid VARCHAR(36) NOT NULL UNIQUE,
    name VARCHAR(200) NOT NULL COMMENT '任务名称',
    seed_urls JSON NOT NULL COMMENT '种子URL列表',
    crawl_type VARCHAR(20) NOT NULL DEFAULT 'breadth' COMMENT 'depth/breadth/incremental',
    max_depth INT UNSIGNED NOT NULL DEFAULT 3,
    max_pages INT UNSIGNED NOT NULL DEFAULT 1000,
    concurrency INT UNSIGNED NOT NULL DEFAULT 10,
    delay_ms INT UNSIGNED NOT NULL DEFAULT 1000,
    respect_robots BOOLEAN NOT NULL DEFAULT TRUE,
    status VARCHAR(20) NOT NULL DEFAULT 'pending' COMMENT 'pending/running/paused/completed/failed',
    pages_crawled INT UNSIGNED NOT NULL DEFAULT 0,
    pages_failed INT UNSIGNED NOT NULL DEFAULT 0,
    last_crawl_at TIMESTAMP NULL,
    schedule_cron VARCHAR(50) COMMENT '定时任务表达式',
    created_by BIGINT UNSIGNED NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_status (status),
    INDEX idx_created_by (created_by),
    FOREIGN KEY (created_by) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='爬虫任务表';

CREATE TABLE IF NOT EXISTS crawl_pages (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    task_id BIGINT UNSIGNED NOT NULL,
    url VARCHAR(1000) NOT NULL,
    url_hash VARCHAR(64) NOT NULL COMMENT 'URL SHA256',
    title VARCHAR(500),
    content LONGTEXT,
    content_type VARCHAR(50),
    http_status INT UNSIGNED,
    depth INT UNSIGNED NOT NULL DEFAULT 0,
    parent_url VARCHAR(1000),
    status VARCHAR(20) NOT NULL DEFAULT 'pending' COMMENT 'pending/crawled/failed/skipped',
    error_message TEXT,
    crawled_at TIMESTAMP NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_task_id (task_id),
    INDEX idx_url_hash (url_hash),
    INDEX idx_status (status),
    FOREIGN KEY (task_id) REFERENCES crawl_tasks(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='爬虫页面表';

-- ============================================================
-- 文档模块
-- ============================================================

CREATE TABLE IF NOT EXISTS documents (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    uuid VARCHAR(36) NOT NULL UNIQUE,
    title VARCHAR(500) NOT NULL,
    file_name VARCHAR(255) NOT NULL,
    file_path VARCHAR(500) NOT NULL,
    file_size BIGINT UNSIGNED NOT NULL DEFAULT 0,
    file_type VARCHAR(50) NOT NULL COMMENT 'pdf/docx/xlsx/md/txt/html',
    mime_type VARCHAR(100),
    content TEXT COMMENT '提取的文本内容',
    page_count INT UNSIGNED,
    language VARCHAR(10),
    author VARCHAR(200),
    uploaded_by BIGINT UNSIGNED NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending' COMMENT 'pending/processing/indexed/failed',
    indexed_at TIMESTAMP NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    INDEX idx_file_type (file_type),
    INDEX idx_status (status),
    INDEX idx_uploaded_by (uploaded_by),
    FOREIGN KEY (uploaded_by) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='文档表';

-- ============================================================
-- 通知模块
-- ============================================================

CREATE TABLE IF NOT EXISTS notifications (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT UNSIGNED NOT NULL,
    type VARCHAR(50) NOT NULL COMMENT '通知类型',
    title VARCHAR(200) NOT NULL,
    content TEXT NOT NULL,
    data JSON COMMENT '附加数据',
    is_read BOOLEAN NOT NULL DEFAULT FALSE,
    read_at TIMESTAMP NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_user_id (user_id),
    INDEX idx_is_read (is_read),
    INDEX idx_created_at (created_at),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='通知表';

-- ============================================================
-- 初始化数据
-- ============================================================

-- 插入默认角色
INSERT INTO roles (name, display_name, description, is_system) VALUES
('super_admin', '超级管理员', '拥有所有权限', TRUE),
('admin', '管理员', '用户管理、内容管理、系统配置', TRUE),
('editor', '编辑', '内容创建、编辑、发布', TRUE),
('user', '普通用户', '搜索、浏览、收藏', TRUE),
('guest', '访客', '只读搜索', TRUE);

-- 插入默认管理员用户 (密码: admin123, bcrypt hash)
INSERT INTO users (uuid, username, email, password_hash, nickname, role, status) VALUES
('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'admin', 'admin@searchx.com', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', '系统管理员', 'super_admin', 1);

-- 关联管理员角色
INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id FROM users u, roles r WHERE u.username = 'admin' AND r.name = 'super_admin';