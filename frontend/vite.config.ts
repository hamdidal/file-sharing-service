import { defineConfig } from 'vite';

export default defineConfig({
  server: {
    port: 3000,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
    },
    // Fallback to index.html for SPA routing
    fs: {
      strict: false,
    },
  },
  // Build configuration
  build: {
    rollupOptions: {
      input: {
        main: './index.html',
      },
    },
    // Fallback for client-side routing in production
    outDir: 'dist',
  },
  // Base path for deployment
  base: '/',
});
