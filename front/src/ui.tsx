import type { ReactNode } from 'react'

const nf0 = new Intl.NumberFormat('ru-RU', { maximumFractionDigits: 0 })
const nf1 = new Intl.NumberFormat('ru-RU', { maximumFractionDigits: 1 })

export const fmt = {
  int: (v: number | null | undefined) => (v == null ? '—' : nf0.format(v)),
  num: (v: number | null | undefined) => (v == null ? '—' : nf1.format(v)),
  pct: (v: number | null | undefined) => (v == null ? '—' : `${nf1.format(v)}%`),
  ms: (v: number | null | undefined) => (v == null ? '—' : `${nf0.format(v)} мс`),
  time: (iso?: string) => (iso ? new Date(iso).toLocaleTimeString('ru-RU') : '—'),
  short: (id?: string) => (id ? id.slice(0, 8) : '—'),
}

const TONE: Record<string, string> = {
  success: 'ok',
  closed: 'ok',
  failure: 'bad',
  open: 'bad',
  technical_error: 'bad',
  timeout: 'warn',
  insufficient_funds: 'warn',
  indeterminate: 'warn',
  half_open: 'warn',
  pending: 'info',
  routing: 'info',
  processing: 'info',
  smart: 'info',
  cheap: 'muted',
  inactive: 'muted',
}

const LABEL: Record<string, string> = {
  success: 'успех',
  failure: 'отказ',
  indeterminate: 'сверяется',
  pending: 'в очереди',
  routing: 'выбор канала',
  processing: 'в канале',
  closed: 'работает',
  open: 'отключён',
  half_open: 'проба',
  technical_error: 'ошибка 500',
  timeout: 'таймаут',
  insufficient_funds: 'нет средств',
  inactive: 'выключен',
}

export function Badge({ value, label }: { value: string; label?: string }) {
  return <span className={`badge ${TONE[value] ?? 'muted'}`}>{label ?? LABEL[value] ?? value}</span>
}

export function Stat({ label, value, sub, tone }: { label: string; value: ReactNode; sub?: ReactNode; tone?: string }) {
  return (
    <div className="stat">
      <div className="stat-label">{label}</div>
      <div className={`stat-value ${tone ?? ''}`}>{value}</div>
      {sub && <div className="stat-sub">{sub}</div>}
    </div>
  )
}

export function ErrorLine({ error }: { error?: string }) {
  if (!error) return null
  return <div className="error">API недоступен: {error}</div>
}

export function Updated({ at }: { at?: Date }) {
  return <span className="muted small">{at ? `обновлено ${at.toLocaleTimeString('ru-RU')}` : 'загрузка…'}</span>
}

/** Подсветка лучшего значения: higher=true — больше лучше. */
export function better(a: number, b: number, higher: boolean): 'ok' | 'bad' | '' {
  // Разницу меньше 1% не подсвечиваем: это шум, а не преимущество стратегии.
  if (Math.abs(a - b) <= Math.max(Math.abs(a), Math.abs(b)) * 0.01) return ''
  return (a > b) === higher ? 'ok' : 'bad'
}
