import { Component, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '.'

function Crash() {
  const { t } = useTranslation()
  return (
    <main className="splash">
      <h1>{t('crash.title')}</h1>
      <p>{t('crash.text')}</p>
      <Button variant="primary" onClick={() => location.assign('/')}>{t('crash.reload')}</Button>
    </main>
  )
}

/** Last resort for bugs: a friendly screen instead of a blank page. */
export class ErrorBoundary extends Component<{ children: ReactNode }, { failed: boolean }> {
  state = { failed: false }
  static getDerivedStateFromError() {
    return { failed: true }
  }
  render() {
    return this.state.failed ? <Crash /> : this.props.children
  }
}
