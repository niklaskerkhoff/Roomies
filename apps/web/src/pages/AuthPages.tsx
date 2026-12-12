import {
  useAcceptInvite, useInvite, useLogin, useLogout, useMe, usePublicConfig, useRegister, useRequestPasswordReset, useResetLink, useResetPassword,
} from '@roomies/core'
import { useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useNavigate, useParams } from 'react-router'
import { Button, ErrorNote, Field, Input, NewPasswordField, Panel, QueryView } from '../ui'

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
      <Link to="/forgot">{t('auth.forgot')}</Link>
    </form>
  )
}

function RegisterForm({ inviteToken }: { inviteToken?: string }) {
  const { t } = useTranslation()
  const register = useRegister()
  return (
    <form onSubmit={(e) => { const f = fields(e); register.mutate({ email: f.email!, password: f.password!, displayName: f.name!, inviteToken }) }}>
      <Field label={t('auth.name')}><Input name="name" autoComplete="given-name" maxLength={40} required /></Field>
      <Field label={t('auth.email')}><Input name="email" type="email" autoComplete="email" required /></Field>
      <NewPasswordField label={t('auth.password')} />
      <ErrorNote error={register.error} />
      <Button type="submit" variant="primary" busy={register.isPending}>{t('auth.register')}</Button>
    </form>
  )
}

/** Whether new accounts need an invite link on this instance. */
const useInviteOnly = () => usePublicConfig().data?.registrationMode === 'invite'

export function LoginPage() {
  const { t } = useTranslation()
  const inviteOnly = useInviteOnly()
  return (
    <AuthShell>
      <Panel title={t('auth.login')}><LoginForm /></Panel>
      <p>{inviteOnly ? t('auth.inviteOnly') : <Link to="/register">{t('auth.toRegister')}</Link>}</p>
    </AuthShell>
  )
}

export function RegisterPage() {
  const { t } = useTranslation()
  const inviteOnly = useInviteOnly()
  return (
    <AuthShell>
      <Panel title={t('auth.register')}>{inviteOnly ? <p>{t('auth.inviteOnly')}</p> : <RegisterForm />}</Panel>
      <p><Link to="/login">{t('auth.toLogin')}</Link></p>
    </AuthShell>
  )
}

/** What to do about a forgotten password depends on how this instance delivers the links. */
export function ForgotPasswordPage() {
  const { t } = useTranslation()
  const config = usePublicConfig()
  const request = useRequestPasswordReset()
  return (
    <AuthShell>
      <Panel title={t('auth.forgot')}>
        <QueryView query={config}>
          {({ passwordReset }) => {
            if (passwordReset === 'admin') return <p>{t('reset.byAdmin')}</p>
            if (request.isSuccess) return <p role="status">{t('reset.sent')}</p>
            return (
              <form onSubmit={(e) => request.mutate(fields(e).email!)}>
                <p>{t('reset.byEmail')}</p>
                <Field label={t('auth.email')}><Input name="email" type="email" autoComplete="email" required /></Field>
                <ErrorNote error={request.error} />
                <Button type="submit" variant="primary" busy={request.isPending}>{t('reset.send')}</Button>
              </form>
            )
          }}
        </QueryView>
      </Panel>
      <p><Link to="/login">{t('auth.backToLogin')}</Link></p>
    </AuthShell>
  )
}

/** Target of reset links: sets a new password and signs in. */
export function ResetPasswordPage() {
  const { t } = useTranslation()
  const { token = '' } = useParams()
  const navigate = useNavigate()
  const link = useResetLink(token)
  const reset = useResetPassword(token)
  return (
    <AuthShell>
      <QueryView query={link}>
        {() => (
          <Panel title={t('reset.title')}>
            <p>{t('reset.hint')}</p>
            <form onSubmit={(e) => reset.mutate(fields(e).password!, { onSuccess: () => navigate('/', { replace: true }) })}>
              <NewPasswordField label={t('reset.newPassword')} />
              <ErrorNote error={reset.error} />
              <Button type="submit" variant="primary" busy={reset.isPending}>{t('reset.submit')}</Button>
            </form>
          </Panel>
        )}
      </QueryView>
      <p><Link to="/login">{t('auth.backToLogin')}</Link></p>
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
                {hasAccount ? <LoginForm /> : <RegisterForm inviteToken={token} />}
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
