import { defineConfig } from 'vite';
import vue from '@vitejs/plugin-vue';

export default defineConfig({
  plugins: [vue()],
  server: {
    open: true,
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://127.0.0.1:3012',
        changeOrigin: true,
      },
      '/ws': {
        target: 'ws://127.0.0.1:3012',
        ws: true,
      },
    },
  },
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    chunkSizeWarningLimit: 1500,
  },
});
