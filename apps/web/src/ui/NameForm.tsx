import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button, ErrorNote, Field, Input } from '.'

/** Text field with its own save button. */
export function NameForm({ label, value, maxLength, mutation }: {
  label: string
  value: string
  maxLength: number
  mutation: { mutate: (name: string) => void; isPending: boolean; error: unknown }
}) {
  const { t } = useTranslation()
  const [name, setName] = useState(value)
  return (
    <form onSubmit={(e) => { e.preventDefault(); mutation.mutate(name) }}>
      <Field label={label}><Input value={name} maxLength={maxLength} required onChange={(e) => setName(e.target.value)} /></Field>
      <ErrorNote error={mutation.error} />
      {name !== value && <Button type="submit" variant="primary" busy={mutation.isPending}>{t('common.save')}</Button>}
    </form>
  )
}
