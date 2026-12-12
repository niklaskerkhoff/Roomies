import '@fontsource/pixelify-sans/latin-400.css'
import '@fontsource/pixelify-sans/latin-600.css'
import './styles.css'
import { createI18n } from '@roomies/i18n'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { I18nextProvider, initReactI18next } from 'react-i18next'
import { registerSW } from 'virtual:pwa-register'
import { App } from './App'

registerSW({ immediate: true })

const i18n = createI18n((i) => i.use(initReactI18next))

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <I18nextProvider i18n={i18n}>
      <App />
    </I18nextProvider>
  </StrictMode>,
)
