import { defineConfig } from 'vitest/config'
import { loadEnv } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, '.', '')
  const proxyTarget = env.VITE_PROXY_TARGET || 'http://127.0.0.1:8000'
  const proxy = { target: proxyTarget, changeOrigin: true }
  return {
    plugins: [react()],
    server: { proxy: { '/api': proxy, '/healthz': proxy, '/readyz': proxy } },
    build: {
      sourcemap: false,
      chunkSizeWarningLimit: 750,
      rolldownOptions: {
        output: {
          codeSplitting: {
            groups: [
              { name: 'react-vendor', test: /node_modules\/(react|react-dom|scheduler|react-router)\// },
              { name: 'antd-icons', test: /node_modules\/@ant-design\/(icons|icons-svg)\// },
              { name: 'rc-components', test: /node_modules\/(@rc-component|rc-[^/]+)\// },
              { name: 'antd-core', test: /node_modules\/(antd|@ant-design)\// },
              { name: 'data-vendor', test: /node_modules\/(@tanstack|axios|zustand|dayjs)\// },
            ],
          },
        },
      },
    },
    test: {
      environment: 'jsdom',
      setupFiles: './src/test/setup.ts',
      css: true,
      restoreMocks: true,
      clearMocks: true,
    },
  }
})
