CREATE TABLE IF NOT EXISTS tracking_events (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    system_name VARCHAR(255) NOT NULL,
    object_id VARCHAR(512) NOT NULL,
    event_name VARCHAR(255) NOT NULL,
    metadata JSON NOT NULL,
    event_time DATETIME(6) NOT NULL,
    PRIMARY KEY (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
