import { createBrowserRouter, redirect } from "react-router-dom";
import LoginPage from "./login";
import CopilotDemo from "./chat"; 
import CodeLab from "./codelab"; 

//检查登录状态
async function checkAuthStatus() {
  try {
    const response = await fetch("http://localhost:8000/users/whoami", {
      method: "GET",
      credentials: "include",
    });
    return response.ok;//直接根据状态码判断
  } catch (error) {
    return false;
  }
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
    element: <CopilotDemo />,
    loader: authLoader,//复用authLoader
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
      const authResult = await authLoader(); //先检查登录状态
      if (authResult) return authResult; //如果未登录，直接返回

      if (!params.id) {
        return redirect("/workspace");
      }
      return null;
    },
  },
]);