import psycopg2
import json
from typing import List, Dict, Any
from pgvector.psycopg2 import register_vector
from parse_agnt import KnowledgePoint 

class VectorDB:
    """
    数据库操作类，用于管理 PostgreSQL 中的向量和结构化知识点数据。
    """
    def __init__(self, dbname, user, password, host="localhost", port=5432):
        self.conn = psycopg2.connect(
            dbname=dbname, user=user, password=password, host=host, port=port
        )
        register_vector(self.conn)
        self._create_tables()

    def _create_tables(self):
        """
        创建或更新项目所需的数据库表。
        """
        cursor = self.conn.cursor()
        cursor.execute("CREATE EXTENSION IF NOT EXISTS vector;")
        
        # 表1: 存储 RAG 教案的文本分块和向量
        cursor.execute("""
            CREATE TABLE IF NOT EXISTS rag_documents (
                id SERIAL PRIMARY KEY,
                file_path VARCHAR(255) NOT NULL,
                chunk_id INT NOT NULL,
                content TEXT,
                embedding vector(1024),
                UNIQUE(file_path, chunk_id)
            )
        """)
        
        # 表2: 存储结构化的知识点及其提问次数
        cursor.execute("""
            CREATE TABLE IF NOT EXISTS knowledge_points (
                id SERIAL PRIMARY KEY,
                file_path VARCHAR(255) NOT NULL,
                name VARCHAR(255) NOT NULL,
                difficulty INT,
                dependencies JSONB,
                teaching_strategy TEXT,
                question_count INT DEFAULT 0,
                UNIQUE(file_path, name)
            )
        """)
        self.conn.commit()
        cursor.close()

    def add_document_chunks(self, file_path: str, chunks: List[str], embeddings: List[List[float]]):
        """批量添加教案的文本块和对应的向量嵌入。"""
        cursor = self.conn.cursor()
        for i, (chunk, embedding) in enumerate(zip(chunks, embeddings)):
            cursor.execute(
                """
                INSERT INTO rag_documents (file_path, chunk_id, content, embedding)
                VALUES (%s, %s, %s, %s)
                ON CONFLICT (file_path, chunk_id) DO NOTHING;
                """,
                (file_path, i, chunk, embedding)
            )
        self.conn.commit()
        cursor.close()

    def add_knowledge_points(self, file_path: str, points: List[KnowledgePoint]):
        """
        批量添加结构化的知识点。如果已存在，则忽略。
        """
        cursor = self.conn.cursor()
        for point in points:
            # 将依赖列表转换为 JSON 字符串
            dependencies_json = json.dumps(point.dependencies)
            cursor.execute(
                """
                INSERT INTO knowledge_points (file_path, name, difficulty, dependencies, teaching_strategy)
                VALUES (%s, %s, %s, %s, %s)
                ON CONFLICT (file_path, name) DO NOTHING;
                """,
                (file_path, point.name, point.difficulty, dependencies_json, point.teaching_strategy)
            )
        self.conn.commit()
        cursor.close()

    def increment_question_count(self, file_path: str, point_name: str):
        """
        为指定的知识点提问次数加一。
        """
        cursor = self.conn.cursor()
        cursor.execute(
            """
            UPDATE knowledge_points
            SET question_count = question_count + 1
            WHERE file_path = %s AND name = %s;
            """,
            (file_path, point_name)
        )
        self.conn.commit()
        cursor.close()

    def get_knowledge_point_names(self, file_path: str) -> List[str]:
        """
        获取指定文件的所有知识点名称列表。
        """
        cursor = self.conn.cursor()
        cursor.execute(
            "SELECT name FROM knowledge_points WHERE file_path = %s ORDER BY id;",
            (file_path,)
        )
        rows = cursor.fetchall()
        cursor.close()
        return [row[0] for row in rows]

    def get_knowledge_point_stats(self, file_path: str) -> List[Dict[str, Any]]:
        """
        获取指定文件的知识点统计数据（名称和提问次数）。
        """
        cursor = self.conn.cursor()
        cursor.execute(
            "SELECT name, question_count FROM knowledge_points WHERE file_path = %s ORDER BY question_count DESC;",
            (file_path,)
        )
        rows = cursor.fetchall()
        cursor.close()
        return [{"name": row[0], "question_count": row[1]} for row in rows]

    def find_similar_chunks(self, vector: List[float], file_path: str, limit: int = 3) -> List[str]:
        """在指定文件中，根据给定向量查找最相似的文本块。"""
        cursor = self.conn.cursor()
        # 将向量转换为 PostgreSQL 向量字符串格式
        vector_str = '[' + ','.join(map(str, vector)) + ']'
        cursor.execute(
            """
            SELECT content FROM rag_documents
            WHERE file_path = %s
            ORDER BY embedding <=> %s::vector
            LIMIT %s
            """,
            (file_path, vector_str, limit)
        )
        rows = cursor.fetchall()
        cursor.close()
        return [row[0] for row in rows] if rows else []

    def is_file_processed(self, file_path: str) -> bool:
        """检查一个文件是否已经被处理和存储（通过检查知识点是否存在）。"""
        cursor = self.conn.cursor()
        cursor.execute("SELECT 1 FROM knowledge_points WHERE file_path = %s LIMIT 1", (file_path,))
        exists = cursor.fetchone() is not None
        cursor.close()
        return exists

    def clear_all_data(self):
        """清空所有表中的数据。"""
        cursor = self.conn.cursor()
        try:
            print("正在清空数据库表...")
            cursor.execute("TRUNCATE TABLE rag_documents, knowledge_points RESTART IDENTITY;")
            self.conn.commit()
            print("数据库已清空。")
        except Exception as e:
            print(f"清空数据库时出错: {e}")
            self.conn.rollback()
        finally:
            cursor.close()

    def close(self):
        """关闭数据库连接。"""
        self.conn.close()

