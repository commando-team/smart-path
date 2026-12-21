import { useState } from 'react'
import type { Attempt, Payment, PaymentStatus } from '../api'
import { api, isFinal } from '../api'
import { usePayments, usePoll } from '../data'
import { Badge, ErrorLine, fmt, Updated } from '../ui'
import { Idempotency } from './Idempotency'

const FILTERS: { key: 'all' | PaymentStatus | 'retry'; label: string }[] = [
  { key: 'all', label: 'все' },
  { key: 'success', label: 'успех' },
  { key: 'failure', label: 'отказ' },
  { key: 'retry', label: 'с переключением' },
]

export function Payments() {
  const { data, error, updatedAt, refresh } = usePayments(3000)
  const [filter, setFilter] = useState<(typeof FILTERS)[number]['key']>('all')
  const rows = (data ?? []).filter((r) =>
    filter === 'all' ? true : filter === 'retry' ? r.attemptsCount > 1 : r.payment.Status === filter,
  )

  return (
    <>
      <div className="page-head">
        <h1>Платежи</h1>
        <Updated at={updatedAt} />
      </div>
      <ErrorLine error={error} />

      <Idempotency onDone={refresh} />

      <div className="tabs">
        {FILTERS.map((f) => (
          <button key={f.key} className={filter === f.key ? 'active' : ''} onClick={() => setFilter(f.key)}>
            {f.label}
          </button>
        ))}
        <span className="muted small">{fmt.int(rows.length)} шт.</span>
      </div>

      <table className="table clickable">
        <thead>
          <tr>
            <th>время</th>
            <th>платёж</th>
            <th>статус</th>
            <th>стратегия</th>
            <th>канал</th>
            <th className="num">попыток</th>
            <th className="num">время</th>
            <th className="num">сумма</th>
            <th className="num">комиссия</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((r) => (
            <tr key={r.payment.ID} onClick={() => (location.hash = `#/payments/${r.payment.ID}`)}>
              <td className="muted">{fmt.time(r.createdAt)}</td>
              <td className="mono">{fmt.short(r.payment.ID)}</td>
              <td>
                <Badge value={r.payment.Status} />
              </td>
              <td>{r.strategy ? <Badge value={r.strategy} /> : '—'}</td>
              <td>{r.channelName ?? '—'}</td>
              <td className={`num ${r.attemptsCount > 1 ? 'warn' : ''}`}>{r.attemptsCount || '—'}</td>
              <td className="num">{r.attempts ? fmt.ms(r.latencyMs) : '—'}</td>
              <td className="num">{fmt.int(r.payment.Amount)}</td>
              <td className="num">{r.feePercent !== undefined ? `${r.feePercent}%` : '—'}</td>
            </tr>
          ))}
          {!rows.length && (
            <tr>
              <td colSpan={9} className="muted empty">
                {data ? 'Платежей пока нет. Запустите поток на странице «Обзор».' : 'Загрузка…'}
              </td>
            </tr>
          )}
        </tbody>
      </table>
    </>
  )
}

export function PaymentDetails({ id }: { id: string }) {
  const { data, error } = usePoll(async () => {
    const [payment, attempts] = await Promise.all([api.getPayment(id), api.getAttempts(id)])
    return { payment, attempts }
  }, 2000)

  return (
    <>
      <div className="page-head">
        <h1>
          <a href="#/payments" className="muted">
            Платежи
          </a>{' '}
          / <span className="mono">{fmt.short(id)}</span>
        </h1>
      </div>
      <ErrorLine error={error} />
      {data && <Details payment={data.payment} attempts={data.attempts} />}
    </>
  )
}

function Details({ payment, attempts }: { payment: Payment; attempts: Attempt[] }) {
  return (
    <>
      <div className="kv wide">
        <span>id</span>
        <b className="mono">{payment.ID}</b>
        <span>статус</span>
        <b>
          <Badge value={payment.Status} />
          {!isFinal(payment.Status) && <span className="muted small"> обновляется…</span>}
        </b>
        <span>сумма</span>
        <b>{fmt.int(payment.Amount)}</b>
        <span>пользователь</span>
        <b className="mono">{payment.UserID}</b>
        <span>ключ идемпотентности</span>
        <b className="mono">{payment.idempotencyKey ?? '—'}</b>
      </div>

      <h2>Путь платежа</h2>
      {!attempts.length && <p className="muted">Попыток ещё нет: платёж в очереди у оркестратора.</p>}
      <ol className="attempts">
        {attempts.map((a) => (
          <li key={a.id} className="attempt">
            <div className="attempt-head">
              <span className="muted">#{a.attemptNumber}</span>
              <b>{a.channelName ?? 'канал не выбран'}</b>
              <Badge value={a.status} />
              <Badge value={a.strategy} />
              <span className="muted small">
                {fmt.time(a.createdAt)} · {fmt.ms(a.latencyMs)}
              </span>
            </div>
            <div className="reason">
              <span className="muted">почему: </span>
              {a.selectionReason}
            </div>
            {a.errorReason && (
              <div className="reason">
                <span className="muted">ответ канала: </span>
                <span className={a.status === 'success' ? 'warn' : 'bad'}>{a.errorReason}</span>
              </div>
            )}
            {a.candidatesSnapshot && a.candidatesSnapshot.length > 0 && (
              <table className="table compact candidates">
                <thead>
                  <tr>
                    <th>кандидат</th>
                    <th className="num">score</th>
                    <th className="num">комиссия</th>
                    <th className="num">успешность</th>
                    <th className="num">задержка</th>
                    <th>состояние</th>
                    <th>решение</th>
                  </tr>
                </thead>
                <tbody>
                  {[...a.candidatesSnapshot]
                    .sort((x, y) => Number(y.eligible) - Number(x.eligible) || (x.score ?? 0) - (y.score ?? 0))
                    .map((c) => (
                      <tr key={c.channelId} className={c.channelId === a.channelId ? 'selected' : c.eligible ? '' : 'dim'}>
                        <td>
                          {c.channelId === a.channelId ? '→ ' : ''}
                          {c.channelName}
                        </td>
                        <td className="num">{c.score ?? '—'}</td>
                        <td className="num">{c.feePercent}%</td>
                        <td className="num">{c.successPercent}%</td>
                        <td className="num">{fmt.ms(c.latencyMs)}</td>
                        <td>
                          <Badge value={c.circuitState} />
                        </td>
                        <td className="small">{c.reason}</td>
                      </tr>
                    ))}
                </tbody>
              </table>
            )}
          </li>
        ))}
      </ol>
      <p className="muted small">smart выбирает канал с наименьшим значением = комиссия×100 + задержка×1 + доля отказов×200. cheap выбирает самую низкую комиссию</p>
    </>
  )
}
