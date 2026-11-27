import { defineConfig } from 'vite'

export default defineConfig({
  build: {
    // Misconfig intencional do lab: sourcemap habilitado no build de "produção".
    sourcemap: true,
  },
})
