import path from 'node:path'
import { defineConfig } from 'vitest/config'

// 单测只覆盖 src/utils 下的纯函数，不加载 uni 插件：
// uni 插件依赖编译期环境，纯函数测试不需要，且加载会让 vitest 变慢。
export default defineConfig({
  resolve: {
    alias: {
      '@': path.resolve(__dirname, 'src'),
      '@recruit/sdk': path.resolve(__dirname, '../../sdk/ts/src/index.ts')
    }
  },
  test: {
    include: ['tests/**/*.test.js'],
    environment: 'node'
  }
})
