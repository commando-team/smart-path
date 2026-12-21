import { useRef, useState } from 'react'
import type { Strategy } from '../api'
import { api, ApiError, pool, uuid } from '../api'
import { fmt } from '../ui'

type Mode = Strategy | 'both'

/** Кнопка «поток платежей»: шлёт POST /payment из браузера с ограниченной параллельностью. */
export function Generator({ onTick }: { onTick?: () => void }) {
  const [count, setCount] = useState(50)
  const [parallel, setParallel] = useState(5)
  const [mode, setMode] = useState<Mode>('both')
  const [amount, setAmount] = useState(1000)
  const [running, setRunning] = useState(false)
  const [done, setDone] = useState(0)
  const [errors, setErrors] = useState(0)
  const stop = useRef(false)

  async function run() {
    stop.current = false
    setRunning(true)
    setDone(0)
    setErrors(0)
    const items = Array.from({ length: count }, (_, i) => i)
    let n = 0
    await pool(items, parallel, async (i) => {
      if (stop.current) return
      const strategy: Strategy = mode === 'both' ? (i % 2 ? 'cheap' : 'smart') : mode
      try {
        await api.pay({ userId: uuid(), amount, strategy, idempotencyKey: `gen-${uuid()}` })
      } catch (e) {
        if (e instanceof ApiError || e instanceof Error) setErrors((x) => x + 1)
      }
      n++
      setDone(n)
      if (n % 10 === 0) onTick?.()
    })
    setRunning(false)
    onTick?.()
  }

  return (
    <div className="panel">
      <div className="panel-head">
        <h3>Поток платежей</h3>
        {running ? (
          <span className="info">
            {fmt.int(done)} / {fmt.int(count)}
          </span>
        ) : done > 0 ? (
          <span className="muted small">
            отправлено {fmt.int(done)}
            {errors > 0 && <span className="bad"> · ошибок {errors}</span>}
          </span>
        ) : null}
      </div>
      <div className="form-row">
        <label>
          платежей
          <input type="number" min={1} max={2000} value={count} onChange={(e) => setCount(+e.target.value)} disabled={running} />
        </label>
        <label>
          параллельно
          <input type="number" min={1} max={20} value={parallel} onChange={(e) => setParallel(+e.target.value)} disabled={running} />
        </label>
        <label>
          сумма
          <input type="number" min={1} value={amount} onChange={(e) => setAmount(+e.target.value)} disabled={running} />
        </label>
        <label>
          стратегия
          <select value={mode} onChange={(e) => setMode(e.target.value as Mode)} disabled={running}>
            <option value="both">smart + cheap</option>
            <option value="smart">smart</option>
            <option value="cheap">cheap</option>
          </select>
        </label>
        {running ? (
          <button className="btn" onClick={() => (stop.current = true)}>
            Остановить
          </button>
        ) : (
          <button className="btn primary" onClick={run} disabled={count < 1 || parallel < 1 || amount < 1}>
            Запустить
          </button>
        )}
      </div>
      {running && (
        <div className="progress">
          <div style={{ width: `${(done / count) * 100}%` }} />
        </div>
      )}
    </div>
  )
}
