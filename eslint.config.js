import js from '@eslint/js'
import boundaries from 'eslint-plugin-boundaries'
import reactHooks from 'eslint-plugin-react-hooks'
import globals from 'globals'
import tseslint from 'typescript-eslint'

// Globals that do not exist in React Native (or must go through an adapter).
const domGlobals = [
  'window', 'document', 'navigator', 'localStorage', 'sessionStorage', 'location', 'history',
  'indexedDB', 'Notification', 'Image', 'HTMLElement', 'Element', 'requestAnimationFrame', 'self', 'globalThis',
]

export default tseslint.config(
  { ignores: ['**/node_modules', '**/dist', '**/dev-dist', '**/*.gen.ts', 'backend', '**/test-results', '**/playwright-report'] },
  js.configs.recommended,
  tseslint.configs.recommended,
  {
    files: ['**/*.{ts,tsx}'],
    plugins: { boundaries, 'react-hooks': reactHooks },
    settings: {
      'import/resolver': { typescript: { project: ['packages/*/tsconfig.json', 'apps/*/tsconfig.json'], noWarnOnMultipleProjects: true } },
      'boundaries/elements': [
        { type: 'api', pattern: 'packages/api' },
        { type: 'core', pattern: 'packages/core' },
        { type: 'scene', pattern: 'packages/scene' },
        { type: 'i18n', pattern: 'packages/i18n' },
        { type: 'web', pattern: 'apps/web' },
      ],
    },
    rules: {
      ...reactHooks.configs.recommended.rules,
      'boundaries/dependencies': ['error', {
        default: 'disallow',
        policies: [
          { from: { element: { type: 'core' } }, allow: { to: { element: { type: 'api' } } } },
          { from: { element: { type: 'core' } }, allow: { to: { element: { type: 'scene' } } } },
          { from: { element: { type: 'web' } }, allow: { to: { element: { types: ['api', 'core', 'scene', 'i18n'] } } } },
        ],
      }],
      '@typescript-eslint/no-unused-vars': ['error', { argsIgnorePattern: '^_' }],
    },
  },
  {
    // Shared packages must run unchanged in React Native.
    files: ['packages/**/*.{ts,tsx}'],
    rules: {
      'no-restricted-globals': ['error', ...domGlobals.map((name) => ({
        name,
        message: 'Shared packages must not use browser APIs. Inject an adapter instead.',
      }))],
      'no-restricted-imports': ['error', {
        paths: ['react-dom', 'react-router', 'pixi.js', 'react-i18next'],
        patterns: ['react-dom/*', '*.css', 'pixi.js/*'],
      }],
    },
  },
  {
    // UI components are dumb: no fetching, data comes from core hooks.
    files: ['apps/web/src/**/*.{ts,tsx}'],
    languageOptions: { globals: globals.browser },
    rules: { 'no-restricted-globals': ['error', { name: 'fetch', message: 'Use the hooks from @roomies/core.' }] },
  },
  { files: ['e2e/**/*.ts', 'tools/**/*.mjs', '*.config.*', 'apps/web/*.ts'], languageOptions: { globals: globals.node } },
)
