import { useMemo } from 'react'
import { useChannels, usePayments } from '../data'
import type { Summary } from '../metrics'
import { summarize } from '../metrics'
import { Badge, better, ErrorLine, fmt, Updated } from '../ui'
import { Generator } from './Generator'

export function Overview() {
  const payments = usePayments(3000)
  const channels = useChannels(3000)
  const { all, smart, cheap } = useMemo(() => {
    const rows = payments.data ?? []
    return {
      all: summarize(rows),
      smart: summarize(rows.filter((r) => r.strategy === 'smart')),
      cheap: summarize(rows.filter((r) => r.strategy === 'cheap')),
    }
  }, [payments.data])

  return (
    <>
      <div className="page-head">
        <h1>Обзор</h1>
        <Updated at={payments.updatedAt} />
      </div>
      <ErrorLine error={payments.error ?? channels.error} />

      <div className="dash">
        <section className="tile hero">
          <span className="tile-label">Конверсия</span>
          <div className={`hero-value ${tone(all.conversion, 90, 70)}`}>{fmt.pct(all.conversion)}</div>
          <div className="tile-sub">
            <b className="ok">{fmt.int(all.byStatus.success)}</b> успех · <b className="bad">{fmt.int(all.byStatus.failure)}</b> отказ
          </div>
        </section>
        <section className="tile">
          <span className="tile-label">Комиссия</span>
          <div className="tile-value">{fmt.pct(all.avgFeePercent)}</div>
          <div className="tile-sub">{fmt.num(all.feePerSuccess)} на платёж</div>
        </section>
        <section className="tile">
          <span className="tile-label">Время</span>
          <div className="tile-value">{fmt.ms(all.avgLatencyMs)}</div>
          <div className="tile-sub">p95 {fmt.ms(all.p95LatencyMs)}</div>
        </section>
        <section className="tile">
          <span className="tile-label">Переключения</span>
          <div className={`tile-value ${all.retryShare && all.retryShare > 20 ? 'warn' : ''}`}>{fmt.pct(all.retryShare)}</div>
          <div className="tile-sub">{fmt.num(all.avgAttempts)} канала на платёж</div>
        </section>
        <section className="tile">
          <span className="tile-label">В работе</span>
          <div className={`tile-value ${all.inFlight ? 'info' : 'muted'}`}>{fmt.int(all.inFlight)}</div>
          <div className="tile-sub">из {fmt.int(all.total)}</div>
        </section>
      </div>

      <Generator onTick={payments.refresh} />

      <div className="split">
        <div className="panel">
          <div className="panel-head">
            <h3>smart · cheap</h3>
          </div>
          <StrategyTable smart={smart} cheap={cheap} />
        </div>
        <div className="panel">
          <div className="panel-head">
            <h3>Каналы</h3>
            <a href="#/channels">→</a>
          </div>
          <div className="chan-list">
            {(channels.data ?? []).map((ch) => (
              <div className="chan-row" key={ch.id}>
                <b>{ch.name}</b>
                {ch.isActive ? <Badge value={ch.circuitState} /> : <Badge value="inactive" />}
                <span className="num">{fmt.pct(ch.successPercent)}</span>
                <span className="num muted">{fmt.ms(ch.latencyMs)}</span>
                <span className="num muted">{ch.feePercent}%</span>
              </div>
            ))}
          </div>
        </div>
      </div>
    </>
  )
}

function tone(v: number | null, good: number, ok: number) {
  if (v == null) return ''
  return v >= good ? 'ok' : v >= ok ? 'warn' : 'bad'
}

function StrategyTable({ smart, cheap }: { smart: Summary; cheap: Summary }) {
  const rows: { label: string; s: number | null; c: number | null; f: (v: number | null) => string; higher: boolean }[] = [
    { label: 'платежей', s: smart.final, c: cheap.final, f: fmt.int, higher: true },
    { label: 'конверсия', s: smart.conversion, c: cheap.conversion, f: fmt.pct, higher: true },
    { label: 'комиссия', s: smart.avgFeePercent, c: cheap.avgFeePercent, f: fmt.pct, higher: false },
    { label: 'время', s: smart.avgLatencyMs, c: cheap.avgLatencyMs, f: fmt.ms, higher: false },
    { label: 'p95', s: smart.p95LatencyMs, c: cheap.p95LatencyMs, f: fmt.ms, higher: false },
    { label: 'переключения', s: smart.retryShare, c: cheap.retryShare, f: fmt.pct, higher: false },
  ]
  return (
    <table className="table compact">
      <thead>
        <tr>
          <th />
          <th className="num">smart</th>
          <th className="num">cheap</th>
        </tr>
      </thead>
      <tbody>
        {rows.map((r, i) => {
          const cmp = i > 0 && r.s != null && r.c != null
          return (
            <tr key={r.label}>
              <td className="muted">{r.label}</td>
              <td className={`num ${cmp ? better(r.s!, r.c!, r.higher) : ''}`}>{r.f(r.s)}</td>
              <td className={`num ${cmp ? better(r.c!, r.s!, r.higher) : ''}`}>{r.f(r.c)}</td>
            </tr>
          )
        })}
      </tbody>
    </table>
  )
}
