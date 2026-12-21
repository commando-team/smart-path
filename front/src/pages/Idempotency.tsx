import { useState } from 'react'
import { api, ApiError, uuid } from '../api'
import { fmt } from '../ui'

interface Shot {
  n: number
  code: number
  paymentId?: string
  note: string
}

/**
 * Сценарий «повтор запроса»: один и тот же ключ идемпотентности уходит несколько раз одновременно.
 * Ожидание: ровно один 201, остальные 200 с тем же paymentId, а запрос с другой суммой получает 409.
 */
export function Idempotency({ onDone }: { onDone?: () => void }) {
  const [repeats, setRepeats] = useState(5)
  const [shots, setShots] = useState<Shot[]>([])
  const [busy, setBusy] = useState(false)
  const [key, setKey] = useState('')

  async function run() {
    setBusy(true)
    const k = `demo-${uuid().slice(0, 8)}`
    const userId = uuid()
    setKey(k)
    const send = async (n: number, amount: number): Promise<Shot> => {
      try {
        const r = await api.pay({ userId, amount, idempotencyKey: k })
        return { n, code: r.status, paymentId: r.data.paymentId, note: r.status === 201 ? 'создан' : 'повтор, вернули тот же платёж' }
      } catch (e) {
        const code = e instanceof ApiError ? e.status : 0
        return { n, code, note: code === 409 ? 'ключ занят другими параметрами — отклонено' : 'ошибка' }
      }
    }
    const same = await Promise.all(Array.from({ length: repeats }, (_, i) => send(i + 1, 1000)))
    const conflict = await send(repeats + 1, 2000)
    conflict.note = `сумма 2000 вместо 1000: ${conflict.note}`
    setShots([...same, conflict])
    setBusy(false)
    onDone?.()
  }

  const ids = new Set(shots.filter((s) => s.paymentId).map((s) => s.paymentId))
  const created = shots.filter((s) => s.code === 201).length
  const ok = shots.length > 0 && ids.size === 1 && created === 1

  return (
    <div className="panel">
      <div className="panel-head">
        <h3>Повторный запрос</h3>
        {shots.length > 0 && (
          <span className={ok ? 'ok' : 'bad'}>
            {ok ? 'один платёж на все повторы' : `создано платежей: ${ids.size}`}
          </span>
        )}
      </div>
      <div className="form-row">
        <label>
          повторов
          <input type="number" min={2} max={50} value={repeats} onChange={(e) => setRepeats(+e.target.value)} disabled={busy} />
        </label>
        <button className="btn primary" onClick={run} disabled={busy || repeats < 2}>
          {busy ? 'Отправляю…' : 'Отправить'}
        </button>
        {key && <span className="muted small mono">ключ {key}</span>}
      </div>
      {shots.length > 0 && (
        <table className="table compact">
          <tbody>
            {shots.map((s) => (
              <tr key={s.n}>
                <td className="muted">#{s.n}</td>
                <td className={`mono ${s.code === 201 ? 'ok' : s.code === 200 ? 'info' : s.code === 409 ? 'warn' : 'bad'}`}>{s.code || 'сеть'}</td>
                <td className="mono">
                  {s.paymentId ? <a href={`#/payments/${s.paymentId}`}>{fmt.short(s.paymentId)}</a> : '—'}
                </td>
                <td className="muted">{s.note}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  )
}
