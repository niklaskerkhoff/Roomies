import { expect, it } from 'vitest'
import { createI18n } from './index'

it('is ready synchronously and speaks German', () => {
  expect(createI18n().t('app.tagline')).toBe('Eure WG in Pixeln')
})
