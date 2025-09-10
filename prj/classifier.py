from pydantic_ai import Agent
from typing import List, Dict, Any
from model.deepseek_model import chat_model as classifier_model
from model.siliconflow_model import embedding_model
from db_store import VectorDB

# --- Agent: 问题分类 Agent ---
CLASSIFIER_SYSTEM_PROMPT = """
你的任务是将用户提出的问题【问题】精确地匹配到【知识点列表】中的一个最相关的知识点。
你必须且只能从【知识点列表】中选择一个作为答案返回。
如果找不到任何相关的知识点，请返回 "无匹配"。
"""

classifier_agent = Agent(
    classifier_model(),
    system_prompt=CLASSIFIER_SYSTEM_PROMPT,
    output_type=str
)

def _classify_question_to_point(question: str, knowledge_points: List[str], db: VectorDB, file_path: str, conversation_history: List[str] = None) -> str:
    """
    （内部函数）将用户问题分类到给定的知识点列表中，使用 embedding 相似性匹配，并考虑对话历史。
    """
    if not knowledge_points:
        return "无匹配"

    # 构建完整查询，包括对话历史
    full_query = question
    if conversation_history:
        recent_history = conversation_history[-3:]  # 最近3个问题
        full_query = " ".join(recent_history) + " " + question

    # 首先尝试使用 embedding 相似性匹配
    try:
        embedding_client, embedding_model_name = embedding_model()
        response = embedding_client.embeddings.create(input=[full_query], model=embedding_model_name)
        query_embedding = response.data[0].embedding
        
        # 获取知识点的 embedding
        knowledge_embeddings = []
        for point in knowledge_points:
            response = embedding_client.embeddings.create(input=[point], model=embedding_model_name)
            knowledge_embeddings.append(response.data[0].embedding)
        
        # 计算余弦相似度
        import numpy as np
        similarities = []
        for emb in knowledge_embeddings:
            similarity = np.dot(query_embedding, emb) / (np.linalg.norm(query_embedding) * np.linalg.norm(emb))
            similarities.append(similarity)
        
        # 找到最相似的
        max_sim_index = np.argmax(similarities)
        max_similarity = similarities[max_sim_index]
        
        # 如果相似度足够高，直接返回
        if max_similarity > 0.75:
            return knowledge_points[max_sim_index]
        
        # 否则，考虑前3个候选，用 LLM 进一步判断
        top_indices = np.argsort(similarities)[-3:][::-1]
        candidate_points = [knowledge_points[i] for i in top_indices if similarities[i] > 0.6]
        
        if candidate_points:
            classifier_prompt = f"问题: '{question}'\n候选知识点: {candidate_points}\n从候选知识点中选择最相关的，如果都不相关返回'无匹配'"
            classification_result = classifier_agent.run_sync(classifier_prompt)
            matched_point = classification_result.output.strip()
            if matched_point in knowledge_points:
                return matched_point
        
    except Exception as e:
        print(f"Embedding 匹配失败: {e}")
    
    # 如果 embedding 失败，回退到 LLM 分类
    classifier_prompt = f"问题: '{question}'\n知识点列表: {knowledge_points}"
    classification_result = classifier_agent.run_sync(classifier_prompt)
    matched_point = classification_result.output

    if matched_point in knowledge_points:
        return matched_point
    else:
        return "无匹配"

def display_stats(stats: List[Dict[str, Any]]):
    """以表格形式显示知识点统计数据"""
    print("\n提问统计")
    if not stats:
        print("暂无数据。")
        return
    
    # 为了美观，计算列宽
    max_name_len = max(len(stat["name"]) for stat in stats) if stats else 10
    header = f"| {'知识点':<{max_name_len}} | {'次数'} |"
    print(header)
    print(f"|{'-' * (max_name_len + 2)}|{'-' * 6}|")
    
    for stat in stats:
        name = stat["name"]
        count = stat["question_count"]
        print(f"| {name:<{max_name_len}} | {count:<4} |")
    print("-" * len(header))


def handle_classification_and_stats(db: VectorDB, file_path: str, question: str, question_history: List[str] = None) -> List[Dict[str, Any]]:
    """
    处理问题分类、更新数据库计数并返回最新统计信息。
    这是 "Agent 3" 的核心业务逻辑。
    """
    # 1. 获取知识点用于分类
    knowledge_point_names = db.get_knowledge_point_names(file_path)
    
    # 2. 分类问题
    matched_point = _classify_question_to_point(question, knowledge_point_names, db, file_path, question_history)

    # 3. 如果匹配，则更新数据库
    if matched_point != "无匹配":
        db.increment_question_count(file_path, matched_point)
        print(f"--> (分类: {matched_point})")
    else:
        print("--> (分类: 未匹配)")

    # 4. 获取并返回最新的统计数据
    return db.get_knowledge_point_stats(file_path)
