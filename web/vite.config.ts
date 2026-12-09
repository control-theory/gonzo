import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig({
  plugins: [react()],
  build: {
    outDir: 'dist',
    sourcemap: false,
    // Keep bundle small for embedding
    rollupOptions: {
      output: {
        // Rolldown (vite 8) only accepts the function form
        manualChunks: (id) => (id.includes('node_modules/recharts/') ? 'recharts' : undefined),
      },
    },
  },
  server: {
    proxy: {
      '/api': 'http://localhost:5718',
      '/ws': {
        target: 'ws://localhost:5718',
        ws: true,
      },
    },
  },
})
