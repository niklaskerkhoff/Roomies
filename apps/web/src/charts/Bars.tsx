import { useTranslation } from 'react-i18next'
import { defaultLanguage } from '@roomies/i18n'

export interface BarRow {
  id: string
  label: string
  value: number
  /** Text next to the bar, defaults to the value. */
  text?: string
}

/** Horizontal bars for amounts. Every bar is labelled, so there is no legend or tooltip. */
export function AmountBars({ rows }: { rows: BarRow[] }) {
  const max = Math.max(1, ...rows.map((r) => r.value))
  return (
    <ul className="bars">
      {rows.map((r) => (
        <li key={r.id}>
          <span className="bar-label">{r.label}</span>
          <span className="bar-track" aria-hidden="true"><span className="bar bar-amount" style={{ width: `${(r.value / max) * 100}%` }} /></span>
          <span className="bar-value">{r.text ?? r.value}</span>
        </li>
      ))}
    </ul>
  )
}

const number = new Intl.NumberFormat(defaultLanguage, { maximumFractionDigits: 2, signDisplay: 'exceptZero' })

/** Bars around a zero line: right is ahead, left is behind. */
export function BalanceBars({ rows }: { rows: BarRow[] }) {
  const { t } = useTranslation()
  const max = Math.max(1, ...rows.map((r) => Math.abs(r.value)))
  return (
    <ul className="bars">
      {rows.map((r) => {
        const value = Math.round(r.value * 100) / 100 || 0 // no negative zero
        const state = value > 0 ? 'ahead' : value < 0 ? 'behind' : 'even'
        const width = (Math.abs(value) / max) * 50
        return (
          <li key={r.id}>
            <span className="bar-label">{r.label}</span>
            <span className="bar-track bar-zero" aria-hidden="true">
              <span className={`bar bar-${state}`} style={{ width: `${width}%`, left: `${value < 0 ? 50 - width : 50}%` }} />
            </span>
            <span className="bar-value">{number.format(value)}<span className="sr-only"> {t(`stats.${state}`)}</span></span>
          </li>
        )
      })}
    </ul>
  )
}
