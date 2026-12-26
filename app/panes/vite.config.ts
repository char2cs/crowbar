import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'
import { TanStackRouterVite } from '@tanstack/router-plugin/vite'
import path from 'path'
import { gitRevision } from './scripts/git-revision'

export default defineConfig({
  plugins: [
    TanStackRouterVite({ target: 'react', autoCodeSplitting: true }),
    react(),
    tailwindcss(),
  ],
  define: {
    __APP_VERSION__: JSON.stringify(gitRevision()),
  },
  worker: { format: 'es' },
  server: { port: 5173 },
  optimizeDeps: {
    include: ['@tauri-apps/api/event'],
  },
  resolve: {
    alias: {
      '@': path.resolve(import.meta.dirname, './src'),
      'remark-mdx': path.resolve(import.meta.dirname, './src/lib/markdown/remark-mdx.ts'),
    },
    dedupe: ['react', 'react-dom'],
  },
  test: {
    environment: 'jsdom',
    environmentOptions: {
      jsdom: { url: 'http://localhost' },
    },
    globals: true,
    setupFiles: ['./src/__tests__/setup.ts'],
    css: { include: [/\/styles\/text\/selection\.css$/] },
    env: { VITE_API_URL: '' },
    alias: [
      {
        find: '@tauri-apps/api/core',
        replacement: path.resolve(
          import.meta.dirname,
          './src/__tests__/__mocks__/tauri-api-core.ts',
        ),
      },
      {
        find: 'katex/dist/katex.min.css',
        replacement: path.resolve(
          import.meta.dirname,
          './src/__tests__/__mocks__/katex-css-stub.ts',
        ),
      },
      {
        find: /^monaco-editor\/esm\/vs\/(?:[^/]+\/)+(\w+)\.worker\?worker$/,
        replacement: path.resolve(
          import.meta.dirname,
          './src/__tests__/__mocks__/monaco-workers/$1.ts',
        ),
      },
    ],
    server: {
      deps: {
        inline: [/@platejs\/math/, /katex/],
      },
    },
    coverage: {
      provider: 'v8',
      reporter: ['text', 'lcov'],
      thresholds: { lines: 66, functions: 60, branches: 56, statements: 65 },
    },
  },
})
