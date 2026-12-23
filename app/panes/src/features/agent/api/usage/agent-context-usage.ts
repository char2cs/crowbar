import type { TelemetryRecord } from '@/core/entities/entity/telemetry-record'

export type AgentContextUsage = NonNullable<TelemetryRecord['context']>
