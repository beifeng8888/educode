import { createBrowserRouter, redirect } from "react-router-dom";
import LoginPage from "./login";
import CopilotDemo from "./chat"; 
import CodeLab from "./codelab"; 

// 定义 authCache 的类型
type AuthCache = {
  status: 'authenticated' | 'unauthenticated' | null;
  timestamp: number;
};

// 新增：全局缓存认证状态
let authCache: AuthCache = {
  status: null,
  timestamp: 0
};

async function checkAuthStatus(): Promise<boolean> {
  // 5分钟内缓存有效
  if (authCache.status && Date.now() - authCache.timestamp < 5 * 60 * 1000) {
    return authCache.status === 'authenticated';
  }

  try {
    const response = await fetch("/api/v1/users/whoami", {
      method: "GET",
      credentials: "include",
    });
    
    const isAuthenticated = response.ok;
    authCache = {
      status: isAuthenticated ? 'authenticated' : 'unauthenticated',
      timestamp: Date.now()
    };
    
    return isAuthenticated;
  } catch (error) {
    console.error("Auth check failed:", error);
    return false;
  }
}

export function invalidateAuthCache() {
  console.log("Authentication cache invalidated.");
  authCache.status = null;
  authCache.timestamp = 0;
}

async function authLoader() {
  const isAuthenticated = await checkAuthStatus();
  if (!isAuthenticated) {
    return redirect("/login");
  }
  return null;
}

export const router = createBrowserRouter([
  {
    path: "/login",
    element: <LoginPage />,
  },
  {
    path: "/",
    loader: async () => {
      const authResult = await authLoader();
      if (authResult) {
        return redirect("/login");
      }
      return redirect("/workspace");
    }
  },
  {
    path: "/workspace",
    element: <CodeLab />,
    loader: authLoader
  },
  {
    path: "/code/:id",
    element: <CopilotDemo />,
    loader: async ({ params }) => {
      const authResult = await authLoader();
      if (authResult) return authResult;
      
      if (!params.id) {
        return redirect("/workspace");
      }
      return { containerId: params.id };
    }
  },
]);

