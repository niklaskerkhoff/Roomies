import { readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { expect, it } from 'vitest'
import { createI18n } from './index'

/** Every key used literally in the apps must exist, a typo would show the raw key to users. */
it('has a German text for every key used in the code', () => {
  const root = join(import.meta.dirname, '../../..')
  const files = ['apps/web/src', 'packages/core/src'].flatMap((dir) =>
    readdirSync(join(root, dir), { recursive: true, encoding: 'utf8' })
      .filter((f) => /\.tsx?$/.test(f) && !f.includes('.test.') && !f.startsWith('realtime/')) // event names look like keys
      .map((f) => join(root, dir, f)))
  const i18n = createI18n()
  const groups = Object.keys(i18n.getResourceBundle('de', 'translation') as object).join('|')
  const literal = new RegExp(`'((?:${groups})\\.[A-Za-z0-9_.]+)'`, 'g')
  const used = new Set(files.flatMap((f) => [...readFileSync(f, 'utf8').matchAll(literal)].map((m) => m[1]!)))
  expect(used.size).toBeGreaterThan(50)
  expect([...used].filter((key) => !i18n.exists(key) && !i18n.exists(key, { count: 2 }))).toEqual([])
})
