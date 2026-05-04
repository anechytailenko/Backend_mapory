CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL, -- Имя обязательно при регистрации
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP
    WITH
        TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- migration.sql

-- 1. Дополняем таблицу пользователей
ALTER TABLE users
ADD COLUMN avatar_url TEXT,
ADD COLUMN role VARCHAR(50) DEFAULT 'Pro Member',
ADD COLUMN storage_limit_bytes BIGINT DEFAULT 16106127360;
-- 15GB в байтах

-- 2. Создаем таблицу фотографий для учета веса
CREATE TABLE photos (
    id SERIAL PRIMARY KEY,
    user_id INTEGER REFERENCES users (id) ON DELETE CASCADE,
    file_size_bytes BIGINT NOT NULL,
    storage_path TEXT NOT NULL,
    created_at TIMESTAMP
    WITH
        TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- migration.sql
ALTER TABLE photos
ADD COLUMN city_name VARCHAR(255),
ADD COLUMN latitude DOUBLE PRECISION,
ADD COLUMN longitude DOUBLE PRECISION;

-- 1. Создаем таблицу альбомов
-- 1. Создаем таблицу альбомов
CREATE TABLE IF NOT EXISTS albums (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL,
    subtitle TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 2. Добавляем колонку album_id в таблицу фотографий
ALTER TABLE photos
ADD COLUMN IF NOT EXISTS album_id INTEGER REFERENCES albums (id) ON DELETE SET NULL;

-- Добавляем колонку для типа контента (image/jpeg, video/mp4 и т.д.)
ALTER TABLE photos
ADD COLUMN mime_type VARCHAR(50) DEFAULT 'image/jpeg';

ALTER TABLE photos ADD COLUMN is_starred BOOLEAN DEFAULT FALSE;

-- migration_comments.sql

CREATE TABLE comments (
    id SERIAL PRIMARY KEY,
    photo_id INTEGER NOT NULL REFERENCES photos (id) ON DELETE CASCADE,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    text TEXT NOT NULL,
    created_at TIMESTAMP
    WITH
        TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Index for performance when loading a photo's viewer
CREATE INDEX idx_comments_photo_id ON comments (photo_id);

-- migration_collaborators.sql

CREATE TABLE IF NOT EXISTS album_collaborators (
    album_id INTEGER NOT NULL REFERENCES albums (id) ON DELETE CASCADE,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role VARCHAR(20) DEFAULT 'member',
    added_at TIMESTAMP
    WITH
        TIME ZONE DEFAULT CURRENT_TIMESTAMP,
        PRIMARY KEY (album_id, user_id)
);

-- Index for performance when checking a user's shared access
CREATE INDEX idx_collab_user_id ON album_collaborators (user_id);