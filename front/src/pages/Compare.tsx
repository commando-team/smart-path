import { useState } from 'react'
import type { ComparisonReport, StrategyMetrics } from '../api'
import { api } from '../api'
import { better, fmt } from '../ui'

interface Row {
  label: string
  get: (m: StrategyMetrics) => number
  f: (v: number) => string
  higher: boolean
}

const ROWS: Row[] = [
  { label: 'конверсия', get: (m) => m.successRatePercent, f: fmt.pct, higher: true },
  { label: 'успешных', get: (m) => m.successCount, f: fmt.int, higher: true },
  { label: 'отказов', get: (m) => m.failureCount, f: fmt.int, higher: false },
  { label: 'средняя комиссия', get: (m) => m.avgFeePercent, f: fmt.pct, higher: false },
  { label: 'комиссия всего', get: (m) => m.totalFeeAmount, f: fmt.int, higher: false },
  { label: 'среднее время платежа', get: (m) => m.avgLatencyMs, f: fmt.ms, higher: false },
  { label: 'обращений к каналам', get: (m) => m.totalAttempts, f: fmt.int, higher: false },
  { label: 'переключений на другой канал', get: (m) => m.retriesCount, f: fmt.int, higher: false },
]

export function Compare() {
  const [eventsCount, setEvents] = useState(1000)
  const [amount, setAmount] = useState(1000)
  const [seed, setSeed] = useState(42)
  const [report, setReport] = useState<ComparisonReport>()
  const [error, setError] = useState<string>()
  const [busy, setBusy] = useState(false)

  async function run() {
    setBusy(true)
    try {
      setReport(await api.compare({ eventsCount, amount, seed }))
      setError(undefined)
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    }
    setBusy(false)
  }

  return (
    <>
      <div className="page-head">
        <h1>Сравнение стратегий</h1>
      </div>

      <div className="panel">
        <div className="form-row">
          <label>
            событий
            <input type="number" min={1} max={10000} value={eventsCount} onChange={(e) => setEvents(+e.target.value)} />
          </label>
          <label>
            сумма
            <input type="number" min={1} value={amount} onChange={(e) => setAmount(+e.target.value)} />
          </label>
          <label>
            сид
            <input type="number" value={seed} onChange={(e) => setSeed(+e.target.value)} />
          </label>
          <button className="btn primary" onClick={run} disabled={busy || eventsCount < 1 || eventsCount > 10000 || amount < 1}>
            {busy ? 'Считаю…' : 'Сравнить'}
          </button>
          <button className="btn ghost" onClick={() => setSeed(Math.floor(Math.random() * 1e6) + 1)}>
            Другой сид
          </button>
        </div>
        {error && <div className="error">Не удалось: {error}</div>}
      </div>

      {report && (
        <table className="table compare">
          <thead>
            <tr>
              <th>
                {fmt.int(report.eventsCount)} × {fmt.int(report.amount)}, сид {report.seed}
              </th>
              <th className="num">cheap</th>
              <th className="num">smart</th>
              <th className="num">smart − cheap</th>
            </tr>
          </thead>
          <tbody>
            {ROWS.map((r) => {
              const c = r.get(report.cheap)
              const s = r.get(report.smart)
              return (
                <tr key={r.label}>
                  <td className="muted">{r.label}</td>
                  <td className={`num ${better(c, s, r.higher)}`}>{r.f(c)}</td>
                  <td className={`num ${better(s, c, r.higher)}`}>{r.f(s)}</td>
                  <td className="num muted">
                    {s - c > 0 ? '+' : ''}
                    {fmt.num(s - c)}
                  </td>
                </tr>
              )
            })}
          </tbody>
        </table>
      )}
    </>
  )
}
