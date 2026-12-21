import { useEffect, useState } from 'react'
import type { Channel, ChannelConfig } from '../api'
import { api, configOf } from '../api'
import type { Baseline } from '../data'
import { readBaseline, saveBaseline, useChannels } from '../data'
import { Badge, ErrorLine, fmt, Updated } from '../ui'

export function Channels() {
  const { data, error, updatedAt, refresh } = useChannels(2000)
  const [baseline, setBaseline] = useState<Baseline>(readBaseline)
  const [editing, setEditing] = useState<string | null>(null)
  const [msg, setMsg] = useState<string>()
  const channels = data ?? []

  // При первом знакомстве с каналом запоминаем его настройки как исходные.
  useEffect(() => {
    if (data?.some((ch) => !baseline[ch.id])) setBaseline(saveBaseline(data, true))
  }, [data, baseline])

  async function apply(ch: Channel, patch: Partial<ChannelConfig>, note: string) {
    try {
      await api.updateChannel(ch.id, { ...configOf(ch), ...patch })
      setMsg(`${ch.name}: ${note}`)
    } catch (e) {
      setMsg(`${ch.name}: не удалось сохранить (${e instanceof Error ? e.message : e})`)
    }
    refresh()
  }

  async function restore(ch: Channel) {
    const b = baseline[ch.id]
    if (!b) return
    const cfg: ChannelConfig = { ...b }
    if (!(b.availableFrom && b.availableTo)) {
      delete cfg.availableFrom
      delete cfg.availableTo
    }
    await apply(ch, cfg, 'исходные настройки восстановлены')
  }

  return (
    <>
      <div className="page-head">
        <h1>Каналы</h1>
        <Updated at={updatedAt} />
      </div>
      <ErrorLine error={error} />
      {msg && <div className="note">{msg}</div>}

      <div className="channels">
        {channels.map((ch) => {
          const b = baseline[ch.id]
          return (
            <section className="channel" key={ch.id}>
              <header>
                <h2>{ch.name}</h2>
                {ch.isActive ? <Badge value={ch.circuitState} /> : <Badge value="inactive" />}
                {ch.circuitState === 'open' && ch.disabledUntil && (
                  <span className="bad small">
                    <Countdown until={ch.disabledUntil} />
                  </span>
                )}
                <button className="btn small ghost edit" onClick={() => setEditing(editing === ch.id ? null : ch.id)}>
                  {editing === ch.id ? 'Закрыть' : 'Править'}
                </button>
              </header>

              <div className="channel-big">
                <div>
                  <span>успешность</span>
                  <b>{ch.successPercent}%</b>
                  <Drift now={ch.successPercent} base={b?.successPercent} unit="%" />
                </div>
                <div>
                  <span>комиссия</span>
                  <b>{ch.feePercent}%</b>
                </div>
                <div>
                  <span>задержка</span>
                  <b>{fmt.int(ch.latencyMs)}</b>
                  <em>мс</em>
                  <Drift now={ch.latencyMs} base={b?.latencyMs} unit=" мс" />
                </div>
              </div>

              <div className="kv">
                <span>запросов</span>
                <b>{fmt.int(ch.totalRequests)}</b>
                <span>отказов</span>
                <b className={ch.failedRequests ? 'bad' : ''}>{fmt.int(ch.failedRequests)}</b>
                <span>подряд</span>
                <b className={ch.consecutiveFailures >= 2 ? 'warn' : ''}>{ch.consecutiveFailures}</b>
                <span>окно, UTC</span>
                <b>{ch.availableFrom && ch.availableTo ? `${ch.availableFrom}–${ch.availableTo}` : 'всегда'}</b>
              </div>

              <div className="channel-actions">
                <button className="btn small" onClick={() => apply(ch, { successPercent: 0 }, 'успешность 0%')}>
                  Уронить
                </button>
                <button className="btn small" onClick={() => apply(ch, { latencyMs: 3000 }, 'задержка 3000 мс')}>
                  Замедлить
                </button>
                <button className="btn small" onClick={() => apply(ch, { isActive: !ch.isActive }, ch.isActive ? 'выключен' : 'включён')}>
                  {ch.isActive ? 'Выключить' : 'Включить'}
                </button>
                <button className="btn small" onClick={() => restore(ch)} disabled={!b}>
                  Восстановить
                </button>
              </div>

              {editing === ch.id && (
                <EditForm
                  channel={ch}
                  onSave={async (cfg) => {
                    await apply(ch, cfg, 'сохранено')
                    setEditing(null)
                  }}
                />
              )}
            </section>
          )
        })}
      </div>

      <details className="help">
        <summary>Как работают сценарии</summary>
        <ul className="dashes">
          <li>«Уронить» ставит успешность в 0%. Стратегия smart сразу уводит трафик с такого канала, поэтому автоотключение лучше показывать потоком cheap</li>
          <li>«Восстановить» возвращает настройки, которые панель запомнила в этом браузере</li>
          <li>
            «Успешность» - это и настройка симулятора, и статистика. Ответы «нет средств» и таймаут, подтверждённый сверкой,
            засчитываются каналу как успех, поэтому «уроненный» канал поднимается за несколько платежей и может не успеть
            отключиться
          </li>
          <li>Задержка - это реальное ожидание в симуляторе канала. «Замедлить» делает каждый платёж через канал на 3 секунды дольше</li>
        </ul>
        <button
          className="btn small ghost"
          onClick={() => {
            setBaseline(saveBaseline(channels))
            setMsg('текущие настройки запомнены как исходные')
          }}
        >
          Запомнить текущие как исходные
        </button>
      </details>
    </>
  )
}

function Drift({ now, base, unit }: { now: number; base?: number; unit: string }) {
  if (base === undefined || base === now) return null
  const d = now - base
  return (
    <span className="drift muted small">
      было {base}
      {unit} ({d > 0 ? '+' : ''}
      {d})
    </span>
  )
}

function Countdown({ until }: { until: string }) {
  const [, tick] = useState(0)
  useEffect(() => {
    const t = setInterval(() => tick((x) => x + 1), 500)
    return () => clearInterval(t)
  }, [])
  const left = Math.max(0, Math.ceil((new Date(until).getTime() - Date.now()) / 1000))
  return <span>ещё {left} с</span>
}

function EditForm({ channel, onSave }: { channel: Channel; onSave: (cfg: ChannelConfig) => Promise<void> }) {
  const [cfg, setCfg] = useState<ChannelConfig>(() => configOf(channel))
  const [windowOn, setWindowOn] = useState(Boolean(channel.availableFrom && channel.availableTo))
  const [saving, setSaving] = useState(false)
  const set = (patch: Partial<ChannelConfig>) => setCfg((c) => ({ ...c, ...patch }))
  const hhmm = /^([01]\d|2[0-3]):[0-5]\d$/
  const windowValid = !windowOn || (hhmm.test(cfg.availableFrom ?? '') && hhmm.test(cfg.availableTo ?? ''))
  const valid = cfg.name.trim() && cfg.feePercent >= 0 && cfg.successPercent >= 0 && cfg.successPercent <= 100 && cfg.latencyMs >= 0 && windowValid

  async function save() {
    setSaving(true)
    const out = { ...cfg }
    if (!windowOn) {
      delete out.availableFrom
      delete out.availableTo
    }
    await onSave(out)
    setSaving(false)
  }

  return (
    <div className="form-row">
      <label>
        название
        <input value={cfg.name} onChange={(e) => set({ name: e.target.value })} />
      </label>
      <label>
        комиссия, %
        <input type="number" min={0} value={cfg.feePercent} onChange={(e) => set({ feePercent: +e.target.value })} />
      </label>
      <label>
        успешность, %
        <input type="number" min={0} max={100} value={cfg.successPercent} onChange={(e) => set({ successPercent: +e.target.value })} />
      </label>
      <label>
        задержка, мс
        <input type="number" min={0} value={cfg.latencyMs} onChange={(e) => set({ latencyMs: +e.target.value })} />
      </label>
      <label className="check">
        <input type="checkbox" checked={cfg.isActive} onChange={(e) => set({ isActive: e.target.checked })} />
        включён
      </label>
      <label className="check">
        <input type="checkbox" checked={windowOn} onChange={(e) => setWindowOn(e.target.checked)} />
        окно доступности
      </label>
      {windowOn && (
        <>
          <label>
            с (UTC)
            <input placeholder="09:00" value={cfg.availableFrom ?? ''} onChange={(e) => set({ availableFrom: e.target.value })} />
          </label>
          <label>
            до (UTC)
            <input placeholder="18:00" value={cfg.availableTo ?? ''} onChange={(e) => set({ availableTo: e.target.value })} />
          </label>
        </>
      )}
      <button className="btn primary" onClick={save} disabled={!valid || saving}>
        Сохранить
      </button>
    </div>
  )
}
