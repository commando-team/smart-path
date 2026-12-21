// Метрики считаются на фронте по последним платежам (GET /payments, до 200) и их попыткам.
// Три оси: конверсия, стоимость, скорость/надёжность — их нужно смотреть вместе, а не по одной.

import type { Attempt, Payment, PaymentStatus, Strategy } from './api'
import { isFinal } from './api'

export interface PaymentRow {
  payment: Payment
  attempts: Attempt[] | undefined
  strategy?: Strategy
  createdAt?: string
  attemptsCount: number
  latencyMs: number
  /** Канал, через который прошёл успешный платёж. */
  channelName?: string
  feePercent?: number
  feeAmount?: number
}

export function buildRow(payment: Payment, attempts: Attempt[] | undefined): PaymentRow {
  const list = attempts ?? []
  const ok = list.find((a) => a.status === 'success')
  const last = list[list.length - 1]
  const via = ok ?? last
  const fee = ok?.candidatesSnapshot?.find((c) => c.channelId === ok.channelId)?.feePercent
  return {
    payment,
    attempts,
    strategy: list[0]?.strategy,
    createdAt: list[0]?.createdAt,
    // Последняя «попытка» без канала — это запись «нет доступных каналов», а не обращение к каналу.
    attemptsCount: list.filter((a) => a.channelId).length,
    latencyMs: list.reduce((s, a) => s + (a.latencyMs || 0), 0),
    channelName: via?.channelName,
    feePercent: fee,
    feeAmount: fee !== undefined ? Math.floor((payment.Amount * fee) / 100) : undefined,
  }
}

export interface Summary {
  total: number
  inFlight: number
  final: number
  byStatus: Record<PaymentStatus, number>
  /** success / (success + failure) */
  conversion: number | null
  avgFeePercent: number | null
  totalFee: number
  feePerSuccess: number | null
  avgLatencyMs: number | null
  p95LatencyMs: number | null
  avgAttempts: number | null
  /** Доля финальных платежей, которым понадобилось больше одного канала. */
  retryShare: number | null
  /** Платежи, где ни одного канала не нашлось. */
  noChannel: number
}

const pct = (a: number, b: number) => (b > 0 ? (a * 100) / b : null)

function percentile(values: number[], p: number): number | null {
  if (!values.length) return null
  const s = [...values].sort((a, b) => a - b)
  return s[Math.min(s.length - 1, Math.ceil((p / 100) * s.length) - 1)]
}

export function summarize(rows: PaymentRow[]): Summary {
  const byStatus = { pending: 0, routing: 0, processing: 0, success: 0, failure: 0, indeterminate: 0 } as Record<PaymentStatus, number>
  for (const r of rows) byStatus[r.payment.Status] = (byStatus[r.payment.Status] ?? 0) + 1

  const final = rows.filter((r) => isFinal(r.payment.Status) && r.attempts)
  const ok = final.filter((r) => r.payment.Status === 'success')
  const withFee = ok.filter((r) => r.feePercent !== undefined)
  const totalFee = withFee.reduce((s, r) => s + (r.feeAmount ?? 0), 0)
  const latencies = final.map((r) => r.latencyMs)
  const finalCount = byStatus.success + byStatus.failure

  return {
    total: rows.length,
    inFlight: byStatus.pending + byStatus.routing + byStatus.processing + byStatus.indeterminate,
    final: finalCount,
    byStatus,
    conversion: pct(byStatus.success, finalCount),
    avgFeePercent: withFee.length ? withFee.reduce((s, r) => s + (r.feePercent ?? 0), 0) / withFee.length : null,
    totalFee,
    feePerSuccess: withFee.length ? totalFee / withFee.length : null,
    avgLatencyMs: latencies.length ? latencies.reduce((a, b) => a + b, 0) / latencies.length : null,
    p95LatencyMs: percentile(latencies, 95),
    avgAttempts: final.length ? final.reduce((s, r) => s + r.attemptsCount, 0) / final.length : null,
    retryShare: pct(final.filter((r) => r.attemptsCount > 1).length, final.length),
    noChannel: final.filter((r) => r.attempts?.some((a) => !a.channelId)).length,
  }
}
