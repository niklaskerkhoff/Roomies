// @vitest-environment jsdom
import { createI18n } from '@roomies/i18n'
import { render, screen } from '@testing-library/react'
import { I18nextProvider, initReactI18next } from 'react-i18next'
import { expect, it } from 'vitest'
import { App } from './App'

it('renders the German shell', () => {
  render(
    <I18nextProvider i18n={createI18n((i) => i.use(initReactI18next))}>
      <App />
    </I18nextProvider>,
  )
  expect(screen.getByText('Eure WG in Pixeln')).toBeTruthy()
})
