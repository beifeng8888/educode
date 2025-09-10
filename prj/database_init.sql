-- 数据库初始化脚本
-- 用于创建knowledge数据库和相关表

-- 创建数据库（如果不存在）
-- 注意：需要以postgres用户身份运行此脚本

-- 启用pgvector扩展
CREATE EXTENSION IF NOT EXISTS vector;

-- 创建rag_documents表：存储RAG教案的文本分块和向量
CREATE TABLE IF NOT EXISTS rag_documents (
    id SERIAL PRIMARY KEY,
    file_path VARCHAR(255) NOT NULL,
    chunk_id INT NOT NULL,
    content TEXT,
    embedding vector(1024),
    UNIQUE(file_path, chunk_id)
);

-- 创建knowledge_points表：存储结构化的知识点及其提问次数
CREATE TABLE IF NOT EXISTS knowledge_points (
    id SERIAL PRIMARY KEY,
    file_path VARCHAR(255) NOT NULL,
    name VARCHAR(255) NOT NULL,
    difficulty INT,
    dependencies JSONB,
    teaching_strategy TEXT,
    question_count INT DEFAULT 0,
    UNIQUE(file_path, name)
);

-- 创建索引以提高查询性能
CREATE INDEX IF NOT EXISTS idx_rag_documents_file_path ON rag_documents(file_path);
CREATE INDEX IF NOT EXISTS idx_knowledge_points_file_path ON knowledge_points(file_path);
CREATE INDEX IF NOT EXISTS idx_rag_documents_embedding ON rag_documents USING ivfflat (embedding vector_cosine_ops);

-- 注释
COMMENT ON TABLE rag_documents IS '存储教案文本分块及其向量嵌入，用于RAG检索';
COMMENT ON TABLE knowledge_points IS '存储结构化知识点信息，包括难度、依赖关系和教学策略';
COMMENT ON COLUMN knowledge_points.question_count IS '该知识点被提问的次数，用于统计分析';
