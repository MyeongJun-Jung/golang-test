import { defineConfig } from 'vite'
import { svelte } from '@sveltejs/vite-plugin-svelte'
import path from 'path';

// https://vite.dev/config/
export default defineConfig({
  plugins: [svelte()],

  build: {
    outDir: "../web/dist",  // 🔥 최종 output 위치
    emptyOutDir: true,      // 빌드 시 폴더 비우기
  },

  resolve: {
    alias: {
      "@": path.resolve(__dirname, "./src"),
    },
  },

  server: {
    port: 5173,
  },
});
