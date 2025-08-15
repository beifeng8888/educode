import { createBrowserRouter, redirect } from "react-router-dom";
import LoginPage from "./pages/login/login";
import CopilotDemo from "./pages/copilot/copilot"; 
import CodeLab from "./pages/codelab/codelab"; 

export const router = createBrowserRouter([
  {
    path: "/login",
    element: <LoginPage />,
  },
  {
    path: "/",
    loader:() => redirect("/workspace"),
  },
  {
    path: "/workspace",
    element: <CodeLab />,
  },
  {
    path: "/code/:id",
    element: <CopilotDemo />,
    // loader 已移除，但保留了对 params 的处理
    loader: async ({ params }) => {
      if (!params.id) {
        return redirect("/workspace");
      }
      // 注意：这里不再能返回数据，因为没有API调用
      // props 将通过其他方式（如useParams）在组件内部获取
      return null; 
    }
  },
]);

