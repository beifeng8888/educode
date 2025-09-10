import os
import json
from pathlib import Path
from typing import List
import re

# --- Web服务框架导入 ---
from flask import Flask, request, jsonify
from flask_cors import CORS

# --- 原有导入 ---
from pydantic_ai import Agent, RunContext
from pydantic_ai.messages import ModelMessage
from langchain_community.document_loaders import TextLoader, UnstructuredPowerPointLoader
from langchain.text_splitter import RecursiveCharacterTextSplitter
from langchain.schema import Document

from model.deepseek_model import chat_model
from model.siliconflow_model import embedding_model
from db_store import VectorDB
from parse_agnt import extract_knowledge_points
from classifier import handle_classification_and_stats, display_stats

# --- 原有初始化函数与配置 ---

def setup_mirrors():
    """设置各种模型下载的国内镜像源"""
    hf_mirrors = ['https://hf-mirror.com', 'https://huggingface.co']
    for mirror in hf_mirrors:
        try:
            import requests
            if requests.head(mirror, timeout=3).status_code == 200:
                os.environ.setdefault('HF_ENDPOINT', mirror)
                print(f"✓ 使用HuggingFace镜像: {mirror}")
                break
        except:
            continue
    os.environ.setdefault('TORCH_HOME', os.path.join(os.path.expanduser('~'), '.cache', 'torch'))
    os.environ.setdefault('HF_HUB_CACHE', os.path.join(os.path.expanduser('~'), '.cache', 'huggingface'))
    os.environ.setdefault('UNSTRUCTURED_CACHE_DIR', os.path.join(os.path.expanduser('~'), '.cache', 'unstructured'))
    print("✓ 已配置国内镜像源")

def estimate_tokens(text: str) -> int:
    """估算文本的token数量"""
    chinese_chars = sum(1 for c in text if '\u4e00' <= c <= '\u9fff')
    english_words = len(text.split()) - chinese_chars
    return chinese_chars + int(english_words * 1.3)

setup_mirrors()

def load_config(config_path='prj/config.json'):
    try:
        with open(config_path, 'r', encoding='utf-8') as f:
            return json.load(f)
    except Exception as e:
        print(f"错误: 加载配置文件失败: {e}")
        exit()

config = load_config()
db_config = config.get('database', {})

try:
    db = VectorDB(
        dbname=db_config.get('name'), user=db_config.get('user'),
        password=db_config.get('password'), host=db_config.get('host'),
        port=db_config.get('port')
    )
    embedding_client, embedding_model_name = embedding_model()
except Exception as e:
    print(f"初始化失败: {e}")
    exit()

# 使用为API优化的、更简单的系统提示
api_system_prompt = """你是一名高级课程助教，请根据我提供的【背景知识】来精准、简练地回答用户的问题。
- 你必须严格基于【背景知识】作答，禁止编造任何不存在的内容。
- 如果【背景知识】不足以回答问题，就直接说：“根据我掌握的资料，无法回答这个问题。”
- 你的回答应清晰、直接，不要添加无关的解释。
"""
chat_agent = Agent(chat_model(), system_prompt=api_system_prompt, output_type=str)


def process_and_store_file(file_path: str):
    """处理单个文件：提取知识点，创建文本块，并存入数据库。"""
    if db.is_file_processed(file_path):
        print(f"INFO: '{Path(file_path).name}' 已处理过，跳过。")
        return
    print(f"INFO: 首次加载 '{Path(file_path).name}'...")
    try:
        file_extension = Path(file_path).suffix.lower()
        if file_extension == '.md':
            loader = TextLoader(file_path, encoding='utf-8')
        elif file_extension == '.pptx':
            loader = UnstructuredPowerPointLoader(file_path)
        else:
            print(f"WARN: 不支持的文件类型: {file_extension}")
            return
        
        documents = loader.load()
        full_content = "\n\n".join([doc.page_content for doc in documents])
        
        knowledge_points_objects = extract_knowledge_points(full_content)
        if not knowledge_points_objects:
            print("WARN: 未能从文件中提取出任何知识点。")
            return
        db.add_knowledge_points(file_path, knowledge_points_objects)

        text_splitter = RecursiveCharacterTextSplitter(chunk_size=400, chunk_overlap=50)
        chunks = text_splitter.split_text(full_content)
        
        if chunks:
            response = embedding_client.embeddings.create(input=chunks, model=embedding_model_name)
            all_embeddings = [item.embedding for item in response.data]
            db.add_document_chunks(file_path, chunks, all_embeddings)
        
        print(f"INFO: '{Path(file_path).name}' 加载完成。")
    except Exception as e:
        print(f"ERROR: 处理文件时出错: {e}")

# --- Web API 服务设置 ---

app = Flask(__name__)
CORS(app)

question_history: List[str] = [] # 内存中维护问题历史，为Agent 3提供上下文
target_file = '' # 全局变量，用于存储当前加载的文件路径

@app.route('/chat', methods=['POST'])
def chat_api():
    """处理来自前端的聊天请求的API端点"""
    data = request.json
    question = data.get('question')
    if not question:
        return jsonify({"error": "请求中缺少 'question' 字段"}), 400
    
    if not target_file:
        return jsonify({"error": "服务器尚未加载教案文件，无法回答问题"}), 500

    print(f"\n💬 收到API请求: {question}")
    
    final_answer = ""
    try:
        # --- Agent 1: RAG 问答流程 ---
        response = embedding_client.embeddings.create(input=[question], model=embedding_model_name)
        query_embedding = response.data[0].embedding
        similar_chunks = db.find_similar_chunks(query_embedding, target_file, limit=3)
        
        # --- 这是修复 `ctx` 错误的核心改动 ---
        if not similar_chunks:
            final_answer = "抱歉，我在知识库中没有找到与您问题相关的信息。"
        else:
            # 将检索到的内容组合成简单的上下文
            context = "\n\n".join(similar_chunks)
            
            # 将上下文和问题组合成一个最终的、清晰的提示
            final_prompt = f"【背景知识】:\n{context}\n\n【用户问题】:\n{question}"
            
            print("INFO: 正在调用大模型生成回答...")
            # 直接用最终的提示来调用 Agent
            result = chat_agent.run_sync(final_prompt)
            final_answer = result.output
        
        print("INFO: Agent 1 (问答) 完成。")

        # --- Agent 3: 分类统计流程 ---
        question_history.append(question)
        updated_stats = handle_classification_and_stats(db, target_file, question, question_history)
        
        # 在后端终端打印最新的统计数据，用于向评委展示
        display_stats(updated_stats)
        print("INFO: Agent 3 (分类统计) 完成。")
        
        return jsonify({"answer": final_answer})

    except Exception as e:
        print(f"ERROR: 处理API请求时发生错误: {e}")
        return jsonify({"error": "服务器内部错误，请检查API服务器的日志。"}), 500

# --- 主程序入口：从命令行工具改造为Web服务器启动器 ---

if __name__ == '__main__':
    globals()['target_file'] = ''
    while True:
        file_input = input("请输入启动服务器所需的教案文件路径: ")
        file_path = Path(file_input.strip())
        if file_path.exists() and file_path.is_file():
            globals()['target_file'] = str(file_path)
            print("INFO: 正在处理文件，请稍候...")
            process_and_store_file(target_file)
            break
        else:
            print("ERROR: 文件不存在或路径无效，请重试。")

    # 初始显示一次统计数据
    print("\n--- 初始知识点统计 ---")
    initial_stats = db.get_knowledge_point_stats(target_file)
    display_stats(initial_stats)
    print("----------------------\n")

    # 启动 Flask Web 服务器
    print(f"🎉 智能体API服务器已准备就绪，在 http://127.0.0.1:5001 等待请求")
    app.run(host='0.0.0.0', port=5001, debug=True)

    # --- 以下是原有的命令行聊天逻辑，我们将其注释掉，以保留代码供评委查看 ---
    """
    # 这个 chat_sys_peompt 和 @chat_agent.tool 配合使用，在我们的API模式下不会被直接触发
    # 保留它是为了展示原作者的完整设计思路
    original_chat_sys_peompt = ''' ... '''

    @chat_agent.tool
    async def retrieve_rag_and_knowledge(ctx: RunContext[str] = None, query: str = "") -> str:
        if not query:
            return "错误：未提供查询。"
        knowledge_point_names = db.get_knowledge_point_names(target_file)
        if not knowledge_point_names:
            return "错误：无法找到该文件的核心知识点。请先确保文件已被处理。"
        knowledge_points_str = "、".join(knowledge_point_names)
        response = embedding_client.embeddings.create(input=[query], model=embedding_model_name)
        query_embedding = response.data[0].embedding
        similar_chunks = db.find_similar_chunks(query_embedding, target_file, limit=3)
        rag_context = "\n\n".join(similar_chunks) if similar_chunks else "没有在教案中找到与问题直接相关的内容。"
        return f"【核心知识点】\n{knowledge_points_str}\n\n【相关教案内容】\n{rag_context}"

    history: List[ModelMessage] = []
    print(f"\n已载入 '{Path(target_file).name}'。可以开始提问了 (输入 'quit' 退出)。")
    
    while True:
        ask = input("\n问: ")
        if ask.lower() == 'quit':
            break
        question_history.append(ask)
        result = chat_agent.run_sync(ask, message_history=history)
        history = result.new_messages()
        print(f"\n答:\n{result.output}")
        updated_stats = handle_classification_and_stats(db, target_file, ask, question_history)
        display_stats(updated_stats)

    db.close()
    print("知识库已关闭")
    """