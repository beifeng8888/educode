import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  server: {
    host: '0.0.0.0', // 允许所有 IP 访问（关键！）
    port: 5173,
    strictPort: true, // 如果端口被占用则报错
    allowedHosts: [  // 正确的放置位置
      'host.containers.internal',
      'host.docker.internal',  // 如果用 Docker
      'localhost',
      '192.168.0.100', 
      '192.168.0.104',   
           // 宿主机 IP
    ],
  },
});
