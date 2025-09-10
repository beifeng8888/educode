import os
from pydantic_ai import Agent
from pydantic_ai.models.openai import OpenAIChatModel
from pydantic_ai.providers.deepseek import DeepSeekProvider

def chat_model(api_key=None):
    '''
    返回deepseek的model
    '''
    if api_key is None:
        api_key = os.getenv("DEEPSEEK_API_KEY")
    if not api_key:
        raise ValueError("DEEPSEEK_API_KEY 未设置，请设置环境变量或传递 api_key 参数")
    api_key = os.getenv("DEEPSEEK_API_KEY")
    model = OpenAIChatModel(
    'deepseek-chat',
    provider=DeepSeekProvider(api_key=api_key),
    )
    return model

