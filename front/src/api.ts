// Клиент к текущему API smart-path. Все пути идут через /api — его снимает прокси (vite dev / nginx).

export type PaymentStatus = 'pending' | 'routing' | 'processing' | 'success' | 'failure' | 'indeterminate'
export type Strategy = 'smart' | 'cheap'
export type CircuitState = 'closed' | 'open' | 'half_open'

export interface Payment {
  ID: string
  UserID: string
  Amount: number
  Status: PaymentStatus
  idempotencyKey?: string
}

export interface Candidate {
  channelId: string
  channelName: string
  eligible: boolean
  score?: number
  reason: string
  feePercent: number
  successPercent: number
  latencyMs: number
  circuitState: CircuitState
}

export interface Attempt {
  id: string
  paymentId: string
  attemptNumber: number
  channelId?: string
  channelName?: string
  strategy: Strategy
  selectionReason: string
  candidatesSnapshot: Candidate[] | null
  status: string
  errorReason?: string
  latencyMs: number
  createdAt: string
}

export interface Channel {
  id: string
  name: string
  isActive: boolean
  feePercent: number
  successPercent: number
  latencyMs: number
  totalRequests: number
  failedRequests: number
  consecutiveFailures: number
  circuitState: CircuitState
  disabledUntil?: string
  availableFrom?: string
  availableTo?: string
}

/** Поля, которые принимает PUT/POST /channels. */
export interface ChannelConfig {
  name: string
  isActive: boolean
  feePercent: number
  successPercent: number
  latencyMs: number
  availableFrom?: string
  availableTo?: string
}

export interface StrategyMetrics {
  strategy: Strategy
  successCount: number
  failureCount: number
  successRatePercent: number
  totalAttempts: number
  retriesCount: number
  totalFeeAmount: number
  avgFeePercent: number
  avgLatencyMs: number
}

export interface ComparisonReport {
  eventsCount: number
  amount: number
  seed: number
  cheap: StrategyMetrics
  smart: StrategyMetrics
}

export class ApiError extends Error {
  status: number
  body: unknown
  constructor(status: number, body: unknown) {
    super(`HTTP ${status}`)
    this.status = status
    this.body = body
  }
}

async function request<T>(method: string, path: string, body?: unknown, headers?: Record<string, string>): Promise<{ status: number; data: T }> {
  const res = await fetch(`/api${path}`, {
    method,
    headers: { ...(body !== undefined ? { 'Content-Type': 'application/json' } : {}), ...headers },
    body: body !== undefined ? JSON.stringify(body) : undefined,
  })
  const text = await res.text()
  let data: unknown = null
  if (text) {
    try {
      data = JSON.parse(text)
    } catch {
      data = text
    }
  }
  if (!res.ok) throw new ApiError(res.status, data)
  return { status: res.status, data: data as T }
}

export const api = {
  listPayments: (limit = 200) => request<Payment[]>('GET', `/payments?limit=${limit}`).then((r) => r.data ?? []),
  getPayment: (id: string) => request<Payment>('GET', `/payment/${id}`).then((r) => r.data),
  getAttempts: (id: string) => request<Attempt[]>('GET', `/payment/${id}/attempts`).then((r) => r.data ?? []),
  pay: (body: { userId: string; amount: number; strategy?: Strategy; idempotencyKey?: string }) =>
    request<{ paymentId: string; status: string }>('POST', '/payment', body),
  listChannels: () => request<Channel[]>('GET', '/channels').then((r) => r.data ?? []),
  createChannel: (cfg: ChannelConfig) => request<Channel>('POST', '/channels', cfg).then((r) => r.data),
  updateChannel: (id: string, cfg: ChannelConfig) => request<Channel>('PUT', `/channels/${id}`, cfg).then((r) => r.data),
  compare: (body: { eventsCount: number; amount: number; seed: number }) =>
    request<ComparisonReport>('POST', '/routing/compare', body).then((r) => r.data),
}

export function configOf(ch: Channel): ChannelConfig {
  const cfg: ChannelConfig = {
    name: ch.name,
    isActive: ch.isActive,
    feePercent: ch.feePercent,
    successPercent: ch.successPercent,
    latencyMs: ch.latencyMs,
  }
  // Окно доступности бэкенд принимает только парой: оба поля или ни одного.
  if (ch.availableFrom && ch.availableTo) {
    cfg.availableFrom = ch.availableFrom
    cfg.availableTo = ch.availableTo
  }
  return cfg
}

/** UUID v4. crypto.randomUUID есть только в secure context (https), а панель может открываться по http. */
export function uuid(): string {
  const b = crypto.getRandomValues(new Uint8Array(16))
  b[6] = (b[6] & 0x0f) | 0x40
  b[8] = (b[8] & 0x3f) | 0x80
  const h = Array.from(b, (x) => x.toString(16).padStart(2, '0')).join('')
  return `${h.slice(0, 8)}-${h.slice(8, 12)}-${h.slice(12, 16)}-${h.slice(16, 20)}-${h.slice(20)}`
}

// indeterminate — промежуточный статус: оркестратор сверяет ответ канала и потом ставит success или идёт дальше.
export const FINAL: PaymentStatus[] = ['success', 'failure']
export const isFinal = (s: PaymentStatus) => FINAL.includes(s)

/** Выполняет задачи с ограничением параллельности. */
export async function pool<T, R>(items: T[], limit: number, fn: (item: T, i: number) => Promise<R>): Promise<R[]> {
  const out: R[] = new Array(items.length)
  let next = 0
  const workers = Array.from({ length: Math.min(limit, items.length) }, async () => {
    while (next < items.length) {
      const i = next++
      out[i] = await fn(items[i], i)
    }
  })
  await Promise.all(workers)
  return out
}
