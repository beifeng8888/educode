import json
import os
from dotenv import load_dotenv
from pydantic_ai.models.openai import OpenAIChatModel
from pydantic_ai.providers.openai import OpenAIProvider
from openai import OpenAI

# 加载 .env 文件中的环境变量
load_dotenv(os.path.join(os.path.dirname(__file__), '..', '.env'))

def _load_config():
    """加载 JSON 配置并合并环境变量"""
    with open('prj/config.json', 'r', encoding='utf-8') as f:
        config = json.load(f)
    
    # 从环境变量中获取 API Key
    api_key = os.getenv("SILICONFLOW_API_KEY")
    if not api_key:
        raise ValueError("请在 .env 文件中设置 SILICONFLOW_API_KEY")
        
    # 将 API Key 添加到嵌入配置中
    if 'embedding' in config:
        config['embedding']['api_key'] = api_key
        
    return config

# 加载一次完整的配置
_config = _load_config()
_embedding_config = _config.get('embedding', {})

def chat_model(model_name='THUDM/glm-4-9b-chat'):
    """创建并返回一个配置好的聊天模型实例"""
    model_instance = OpenAIChatModel(
        model_name, 
        provider=OpenAIProvider(
            base_url=_embedding_config.get('base_url'),
            api_key=_embedding_config.get('api_key'),
        ),
    )
    return model_instance

def embedding_model():
    """
    创建并返回一个用于生成嵌入的 OpenAI 客户端实例和模型名称。
    """
    client = OpenAI(
        base_url=_embedding_config.get('base_url'),
        api_key=_embedding_config.get('api_key'),
    )
    model_name = _embedding_config.get('model')
    return client, model_name
