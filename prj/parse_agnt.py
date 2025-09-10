from pydantic import BaseModel, Field
from pydantic_ai import Agent
from model.deepseek_model import chat_model
from typing import List


class KnowledgePoint(BaseModel):
    """定义单个知识点的结构"""
    name: str = Field(..., description="知识点的核心名称")
    difficulty: int = Field(..., description="难度评级 (1-5)", ge=1, le=5)
    dependencies: List[str] = Field(default_factory=list, description="学习此知识点前需要掌握的前置知识点列表")
    teaching_strategy: str = Field(..., description="推荐的教学策略")

def extract_knowledge_points(file_content: str) -> List[KnowledgePoint]:
    """
    使用Agent分析教案文本，并直接返回结构化的知识点对象列表。
    """
    prompt = '''
    ### 角色：
    你是一名专业的编程教育分析专家，你的任务是精确地从教案中提取结构化信息。

    ### 任务：
    请根据用户提供的教案内容，识别出所有的核心知识点，并为每个知识点提取以下信息：
    1.  **name**: 知识点的简洁、明确的名称。
    2.  **difficulty**: 为知识点评定难度等级 (1-5分制),按照实际情况给分，不要过于夸大。
    3.  **dependencies**: 列出学习该知识点前必须掌握的其他知识点名称。如果没有，则返回空列表。
    4.  **teaching_strategy**: 从给定的策略库中为该知识点推荐最合适的教学方法。

    ### 策略库参考:
    -   讲授演示 (概念介绍)
    -   跟随练习 (基础技能)
    -   案例驱动 (核心应用)
    -   项目导向 (综合应用)
    -   专题研讨 (高阶难点)
    -   错误教学法 (易错点)
    -   可视化图解 (抽象概念)
    -   正反案例对比 (实践对比)

    ### 限制:
    -   严格按照定义的 `KnowledgePoint` JSON 结构输出，不要添加任何额外的解释或文本。
    '''

    # Agent 现在被配置为直接输出一个 KnowledgePoint 对象的列表
    parse_agent = Agent(
        chat_model(),
        system_prompt=prompt,
        output_type=List[KnowledgePoint],
    )

    result = parse_agent.run_sync(file_content)
    return result.output

# 用于直接运行此脚本时进行测试
if __name__ == '__main__':
    try:
        with open(r'file/Python编程入门课教案.md', 'r', encoding='utf-8') as f:
            text = f.read()
        
        knowledge_points = extract_knowledge_points(text)
        
        for point in knowledge_points:
            print(f"知识点: {point.name}")
            print(f"  - 难度: {point.difficulty}")
            print(f"  - 前置依赖: {', '.join(point.dependencies) if point.dependencies else '无'}")
            print(f"  - 教学策略: {point.teaching_strategy}")
            print("-" * 20)

    except Exception as e:
        print(f"发生错误: {e}")