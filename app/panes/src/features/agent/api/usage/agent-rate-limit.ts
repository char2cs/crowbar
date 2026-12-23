import type { TelemetryRecord } from '@/core/entities/entity/telemetry-record'

export type AgentRateLimit = NonNullable<TelemetryRecord['rateLimits']>[number]
