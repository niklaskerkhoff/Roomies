import { useAcceptInvite, useInvite, useLogin, useLogout, useMe, useRegister } from '@roomies/core'
import { useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useNavigate, useParams } from 'react-router'
import { Button, ErrorNote, Field, Input, Panel, QueryView } from '../ui'

function AuthShell({ children }: { children: React.ReactNode }) {
  const { t } = useTranslation()
  return (
    <main className="page auth">
      <header className="brand">
        <img src="/icons/icon-192.png" alt="" width={96} height={96} />
        <h1>{t('app.name')}</h1>
        <p>{t('app.tagline')}</p>
      </header>
      {children}
    </main>
  )
}

const fields = (event: FormEvent<HTMLFormElement>) => {
  event.preventDefault()
  return Object.fromEntries(new FormData(event.currentTarget)) as Record<string, string>
}

function LoginForm() {
  const { t } = useTranslation()
  const login = useLogin()
  return (
    <form onSubmit={(e) => { const f = fields(e); login.mutate({ email: f.email!, password: f.password! }) }}>
      <Field label={t('auth.email')}><Input name="email" type="email" autoComplete="email" required /></Field>
      <Field label={t('auth.password')}><Input name="password" type="password" autoComplete="current-password" required /></Field>
      <ErrorNote error={login.error} />
      <Button type="submit" variant="primary" busy={login.isPending}>{t('auth.login')}</Button>
    </form>
  )
}

function RegisterForm() {
  const { t } = useTranslation()
  const register = useRegister()
  return (
    <form onSubmit={(e) => { const f = fields(e); register.mutate({ email: f.email!, password: f.password!, displayName: f.name! }) }}>
      <Field label={t('auth.name')}><Input name="name" autoComplete="given-name" maxLength={40} required /></Field>
      <Field label={t('auth.email')}><Input name="email" type="email" autoComplete="email" required /></Field>
      <Field label={t('auth.password')} hint={t('auth.passwordHint')}>
        <Input name="password" type="password" autoComplete="new-password" minLength={10} maxLength={200} required />
      </Field>
      <ErrorNote error={register.error} />
      <Button type="submit" variant="primary" busy={register.isPending}>{t('auth.register')}</Button>
    </form>
  )
}

export function LoginPage() {
  const { t } = useTranslation()
  return (
    <AuthShell>
      <Panel title={t('auth.login')}><LoginForm /></Panel>
      <p><Link to="/register">{t('auth.toRegister')}</Link></p>
    </AuthShell>
  )
}

export function RegisterPage() {
  const { t } = useTranslation()
  return (
    <AuthShell>
      <Panel title={t('auth.register')}><RegisterForm /></Panel>
      <p><Link to="/login">{t('auth.toLogin')}</Link></p>
    </AuthShell>
  )
}

/** Target of invite links: authenticates if necessary, then joins the household. */
export function JoinPage() {
  const { t } = useTranslation()
  const { token = '' } = useParams()
  const navigate = useNavigate()
  const me = useMe()
  const invite = useInvite(token)
  const accept = useAcceptInvite()
  const logout = useLogout()
  const [hasAccount, setHasAccount] = useState(false)
  return (
    <AuthShell>
      <QueryView query={invite}>
        {({ householdName }) => (
          <Panel title={t('join.title', { name: householdName })}>
            {me.data ? (
              <>
                <p>{t('join.as', { name: me.data.user.displayName })}</p>
                <ErrorNote error={accept.error} />
                <div className="button-row">
                  <Button variant="primary" busy={accept.isPending} onClick={() => accept.mutate(token, { onSuccess: () => navigate('/', { replace: true }) })}>
                    {t('join.accept')}
                  </Button>
                  <Button variant="quiet" onClick={() => logout.mutate()}>{t('auth.logout')}</Button>
                </div>
              </>
            ) : (
              <>
                {hasAccount ? <LoginForm /> : <RegisterForm />}
                <Button variant="quiet" onClick={() => setHasAccount(!hasAccount)}>
                  {t(hasAccount ? 'auth.toRegister' : 'auth.toLogin')}
                </Button>
              </>
            )}
          </Panel>
        )}
      </QueryView>
    </AuthShell>
  )
}
