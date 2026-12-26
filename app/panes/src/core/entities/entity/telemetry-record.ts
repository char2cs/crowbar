interface ContextUsage {
  capacityTokens?: number
  usedTokens?: number
  usedPercent?: number
  remainingPercent?: number
}

interface RateLimit {
  id: string
  label?: string
  usedPercent?: number
  resetsAt?: string
}

export interface TelemetryRecord {
  observedAt: string
  source: 'callback' | 'probe'
  context?: ContextUsage
  rateLimits?: RateLimit[]
  cost?: { totalUsd?: number; apiDurationMs?: number }
  model?: { id: string; displayName?: string }
}
