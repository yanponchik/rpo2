import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react' // плагин react для vite

export default defineConfig({
  plugins: [react()], // плагин react
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://127.0.0.1:8081',
        changeOrigin: true, // видит host целевого api
      },
    },
  },
})
