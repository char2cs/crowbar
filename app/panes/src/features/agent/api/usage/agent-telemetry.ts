import type { AgentContextUsage } from '@/features/agent/api/usage/agent-context-usage'
import type { AgentRateLimit } from '@/features/agent/api/usage/agent-rate-limit'

export interface AgentTelemetry {
  observedAt: string
  source: 'callback' | 'probe'
  context?: AgentContextUsage
  rateLimits?: AgentRateLimit[]
  cost?: { totalUsd?: number; apiDurationMs?: number }
  model?: { id: string; displayName?: string }
}
