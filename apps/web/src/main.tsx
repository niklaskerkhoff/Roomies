import '@fontsource/jersey-10/latin-400.css'
import '@fontsource/pixelify-sans/latin-600.css'
import './styles.css'
import { CoreProvider, createApiClient, createQueryClient } from '@roomies/core'
import { createI18n } from '@roomies/i18n'
import { onlineManager, QueryClientProvider } from '@tanstack/react-query'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { I18nextProvider, initReactI18next } from 'react-i18next'
import { BrowserRouter } from 'react-router'
import { registerSW } from 'virtual:pwa-register'
import { webPush } from './adapters/push'
import { webStorage } from './adapters/storage'
import { App } from './App'
import { ErrorBoundary } from './ui/ErrorBoundary'
import { watchInstallPrompt } from './install'
import { loadSprites } from './sprites/assets'
import { UpdatePrompt } from './ui/UpdatePrompt'
import { watchUpdates } from './update'

watchUpdates(registerSW)
// Only changes are detected automatically, not a start without a connection.
onlineManager.setOnline(navigator.onLine)
watchInstallPrompt()

const i18n = createI18n((i) => i.use(initReactI18next))
const queryClient = createQueryClient()
const services = {
  api: createApiClient(),
  storage: webStorage,
  push: webPush,
  realtimeUrl: (householdId: string) => `${location.origin.replace(/^http/, 'ws')}/api/v1/ws?household=${householdId}`,
}

await loadSprites()

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <I18nextProvider i18n={i18n}>
      <QueryClientProvider client={queryClient}>
        <CoreProvider services={services}>
          <ErrorBoundary>
            <UpdatePrompt />
            <BrowserRouter>
              <App />
            </BrowserRouter>
          </ErrorBoundary>
        </CoreProvider>
      </QueryClientProvider>
    </I18nextProvider>
  </StrictMode>,
)
