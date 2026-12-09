import path from 'node:path'
import { defineConfig } from 'vite'
import uni from '@dcloudio/vite-plugin-uni'

export default defineConfig({
  plugins: [uni()],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, 'src'),
      '@recruit/sdk': path.resolve(__dirname, '../../sdk/ts/src/index.ts')
    }
  },
  server: {
    host: '127.0.0.1',
    port: 8090,
    watch: {
      ignored: ['**/*.tmpdir/**', '**/*.tmp', '**/.*.swp', '**/*~']
    }
  }
})
