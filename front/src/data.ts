import { useCallback, useEffect, useRef, useState } from 'react'
import type { Attempt, Channel, Payment } from './api'
import { api, isFinal, pool } from './api'
import type { PaymentRow } from './metrics'
import { buildRow } from './metrics'

/** Попытки финального платежа больше не меняются — кешируем их на всю сессию вкладки. */
const attemptsCache = new Map<string, Attempt[]>()

export function usePoll<T>(load: () => Promise<T>, intervalMs: number) {
  const [data, setData] = useState<T | undefined>()
  const [error, setError] = useState<string | undefined>()
  const [updatedAt, setUpdatedAt] = useState<Date | undefined>()
  const loadRef = useRef(load)
  useEffect(() => {
    loadRef.current = load
  })
  const busy = useRef(false)

  const refresh = useCallback(async () => {
    if (busy.current) return
    busy.current = true
    try {
      setData(await loadRef.current())
      setError(undefined)
      setUpdatedAt(new Date())
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    } finally {
      busy.current = false
    }
  }, [])

  useEffect(() => {
    refresh()
    if (!intervalMs) return
    const t = setInterval(() => {
      if (document.visibilityState === 'visible') refresh()
    }, intervalMs)
    return () => clearInterval(t)
  }, [refresh, intervalMs])

  return { data, error, updatedAt, refresh }
}

/** Попытки незавершённых платежей — только на один проход. */
const tmp = new Map<string, Attempt[]>()

export async function loadRows(limit = 200): Promise<PaymentRow[]> {
  const payments: Payment[] = await api.listPayments(limit)
  const need = payments.filter((p) => !attemptsCache.has(p.ID))
  await pool(need, 8, async (p) => {
    try {
      const attempts = await api.getAttempts(p.ID)
      if (isFinal(p.Status)) attemptsCache.set(p.ID, attempts)
      else tmp.set(p.ID, attempts)
    } catch {
      /* платёж мог ещё не дойти до оркестратора — покажем без попыток */
    }
  })
  const rows = payments.map((p) => buildRow(p, attemptsCache.get(p.ID) ?? tmp.get(p.ID)))
  tmp.clear()
  return rows
}
export const usePayments = (intervalMs = 3000) => usePoll(loadRows, intervalMs)
export const useChannels = (intervalMs = 2000) => usePoll<Channel[]>(api.listChannels, intervalMs)

// ---- «исходные» настройки каналов для сценариев ----
// Статистика оркестратора перезаписывает successPercent и latencyMs канала (скользящее среднее),
// поэтому исходные значения храним в браузере и возвращаем их кнопкой «Восстановить».

const BASELINE_KEY = 'smart-path.baseline.v1'
export type Baseline = Record<string, Pick<Channel, 'name' | 'isActive' | 'feePercent' | 'successPercent' | 'latencyMs' | 'availableFrom' | 'availableTo'>>

export function readBaseline(): Baseline {
  try {
    return JSON.parse(localStorage.getItem(BASELINE_KEY) ?? '{}')
  } catch {
    return {}
  }
}

export function saveBaseline(channels: Channel[], onlyMissing = false) {
  const b = readBaseline()
  for (const ch of channels) {
    if (onlyMissing && b[ch.id]) continue
    b[ch.id] = {
      name: ch.name,
      isActive: ch.isActive,
      feePercent: ch.feePercent,
      successPercent: ch.successPercent,
      latencyMs: ch.latencyMs,
      availableFrom: ch.availableFrom,
      availableTo: ch.availableTo,
    }
  }
  localStorage.setItem(BASELINE_KEY, JSON.stringify(b))
  return b
}
