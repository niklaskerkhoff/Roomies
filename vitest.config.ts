import { defineConfig } from 'vitest/config'

// Component tests opt into a DOM with a `// @vitest-environment jsdom` comment.
export default defineConfig({
  test: {
    include: ['packages/*/src/**/*.test.{ts,tsx}', 'apps/web/src/**/*.test.{ts,tsx}'],
    restoreMocks: true,
  },
})
