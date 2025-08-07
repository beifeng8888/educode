import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  server: {
    proxy: {
      '/apis': {
        target: 'http://172.16.18.2:31518',
        changeOrigin: true,
        rewrite: (path) => path.replace(/^\/apis/, ''),
        configure: (proxy) => {
          proxy.on('proxyReq', (req) => {
            console.log('Proxy Request:', req.path)
          })
          
        },
        headers:{
          'X-Forwarded-Proto': 'https',
          'X-Educode-Env': 'dev'
        },
      }
    }
  }
})