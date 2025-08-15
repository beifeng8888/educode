// src/utils/api.ts

/**
 * 一个带有自动认证重定向功能的 fetch 封装。
 * 这是应用中所有受保护API请求的统一出口。
 */
export async function fetchWithAuth(
  input: RequestInfo | URL,
  init?: RequestInit
): Promise<Response> {
  // 确保所有请求都携带 cookie
  const options = {
    ...init,
    credentials: 'include' as RequestCredentials,
  };

  const response = await fetch(input, options);

  // 捕获到 401 Unauthorized 状态
  if (response.status === 401) {
    // 执行重定向到登录页
    window.location.href = '/login';

    // 抛出一个错误来中断当前代码的执行流
    // 这样调用方就不会继续处理无效的响应了
    throw new Error('会话过期或未授权');
  }

  return response;
}