import { ApiError } from '@roomies/core'
import { useEffect, useRef, type ButtonHTMLAttributes, type InputHTMLAttributes, type ReactNode, type SelectHTMLAttributes } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useNavigate, type LinkProps } from 'react-router'

type Variant = 'default' | 'primary' | 'danger' | 'quiet'

export function Button({ variant = 'default', busy = false, className = '', disabled, ...props }: ButtonHTMLAttributes<HTMLButtonElement> & { variant?: Variant; busy?: boolean }) {
  return <button type="button" {...props} disabled={disabled || busy} aria-busy={busy || undefined} className={`button button-${variant} ${className}`} />
}

export function ButtonLink({ variant = 'default', className = '', ...props }: LinkProps & { variant?: Variant }) {
  return <Link {...props} className={`button button-${variant} ${className}`} />
}

export function Panel({ title, actions, children, className = '' }: { title?: ReactNode; actions?: ReactNode; children: ReactNode; className?: string }) {
  return (
    <section className={`panel ${className}`}>
      {(title || actions) && (
        <header className="panel-header">
          {title && <h2>{title}</h2>}
          {actions}
        </header>
      )}
      {children}
    </section>
  )
}

/** Screen frame with title and optional back button. */
export function Page({ title, back, actions, children }: { title: ReactNode; back?: string | true; actions?: ReactNode; children: ReactNode }) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  return (
    <main className="page">
      <header className="page-header">
        {back && (
          <button type="button" className="back" aria-label={t('common.back')} onClick={() => (back === true ? navigate(-1) : navigate(back))}>
            ◄
          </button>
        )}
        <h1>{title}</h1>
        {actions}
      </header>
      {children}
    </main>
  )
}

export function Field({ label, hint, children }: { label: ReactNode; hint?: ReactNode; children: ReactNode }) {
  return (
    <label className="field">
      <span className="field-label">{label}</span>
      {children}
      {hint && <small>{hint}</small>}
    </label>
  )
}

export const Input = (props: InputHTMLAttributes<HTMLInputElement>) => <input className="input" {...props} />
export const Select = (props: SelectHTMLAttributes<HTMLSelectElement>) => <select className="input" {...props} />

/** Password input for choosing a new password. The server checks the rest of the rules. */
export function NewPasswordField({ label }: { label: ReactNode }) {
  const { t } = useTranslation()
  return (
    <Field label={label} hint={t('auth.passwordHint')}>
      <Input name="password" type="password" autoComplete="new-password" minLength={10} maxLength={200} required />
    </Field>
  )
}

/** Modal dialog, shown as long as it is rendered. */
export function Dialog({ title, onClose, children }: { title: string; onClose: () => void; children: ReactNode }) {
  const ref = useRef<HTMLDialogElement>(null)
  useEffect(() => {
    const dialog = ref.current!
    if (dialog.showModal) dialog.showModal()
    else dialog.open = true // jsdom
    return () => dialog.close?.()
  }, [])
  return (
    <dialog ref={ref} className="dialog" aria-label={title} onCancel={(e) => { e.preventDefault(); onClose() }}>
      <Panel title={title}>{children}</Panel>
    </dialog>
  )
}

export function Checkbox({ label, ...props }: InputHTMLAttributes<HTMLInputElement> & { label: ReactNode }) {
  return (
    <label className="checkbox">
      <input type="checkbox" {...props} />
      <span>{label}</span>
    </label>
  )
}

/** Shows a translated message for a failed request, nothing without an error. */
export function ErrorNote({ error }: { error: unknown }) {
  const { t } = useTranslation()
  if (!error) return null
  const { code, retryAfter = 60 } = error instanceof ApiError ? error : { code: 'unknown' }
  // The count is only used by `rate_limited`.
  return <p className="error-note" role="alert">{t([`errors.${code}`, 'errors.unknown'], { count: Math.ceil(retryAfter / 60) })}</p>
}

export function Loading() {
  const { t } = useTranslation()
  return <div className="loading" role="status"><span aria-hidden="true">■ ■ ■</span><span className="sr-only">{t('common.loading')}</span></div>
}

export function Empty({ children }: { children: ReactNode }) {
  return <p className="empty">{children}</p>
}

interface QueryLike<T> {
  data: T | undefined
  error: unknown
  isPending: boolean
  refetch: () => unknown
}

/** Renders loading and error states of a query; cached data wins over a failed refresh. */
export function QueryView<T>({ query, children }: { query: QueryLike<T>; children: (data: T) => ReactNode }) {
  const { t } = useTranslation()
  if (query.data !== undefined) return children(query.data)
  if (query.isPending) return <Loading />
  return (
    <Panel>
      <ErrorNote error={query.error} />
      <Button onClick={() => void query.refetch()}>{t('common.retry')}</Button>
    </Panel>
  )
}
