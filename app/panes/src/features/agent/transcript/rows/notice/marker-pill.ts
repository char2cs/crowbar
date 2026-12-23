import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import type { MarkerItem } from '@/features/agent/stores/item/dialogue/marker-item'
import { markerFailure, stoppedByYou } from '@/features/agent/transcript/lib/failure/marker-failure'
import { moveLabel } from '@/features/agent/transcript/rows/notice/move-marker'

interface Pill {
  label: string
  testId: string
}

type PillBuilder = (item: MarkerItem, providers: AgentProvider[]) => Pill

const DEFAULT = 'default'

const STOP_TEST_IDS: Record<string, string> = {
  turn_failed: 'agent-failed-divider',
  session_lost: 'agent-session-lost-divider',
  runner_exited: 'agent-exit-divider',
}

const FIXED_PILLS: Record<string, Pill> = {
  compaction_ended: { label: 'Compacted', testId: 'agent-compaction-divider' },
  from_record: {
    label: 'Session lost · continued from Crowbar’s record',
    testId: 'agent-from-record-divider',
  },
}

function switchedTo(providers: AgentProvider[], id: string | undefined) {
  const name = providers.find((p) => p.id === id)?.displayName ?? id
  return `Switched to ${name || 'a different provider'}`
}

const BUILT_PILLS: Record<string, PillBuilder> = {
  turn_interrupted: (item) => ({
    label: stoppedByYou(item.reason) ? 'Interrupted · you stopped this turn' : 'Interrupted',
    testId: 'agent-interrupted-divider',
  }),
  provider_switched: (item, providers) => ({
    label: switchedTo(providers, item.detail),
    testId: 'agent-provider-switch-divider',
  }),
  model_changed: (item) => ({
    label: `Model: ${item.detail || DEFAULT}`,
    testId: 'agent-model-switch-divider',
  }),
  effort_changed: (item) => ({
    label: `Effort: ${item.detail || DEFAULT}`,
    testId: 'agent-effort-switch-divider',
  }),
  move: (item) => ({ label: moveLabel(item.move), testId: 'agent-move-divider' }),
}

function launchPill(parts: NonNullable<MarkerItem['parts']>, providers: AgentProvider[]): Pill {
  const said = parts.map(({ marker, detail }) => {
    if (marker === 'provider_switched') return switchedTo(providers, detail)
    if (marker === 'model_changed') return detail || 'default model'
    return `${detail || DEFAULT} effort`
  })
  return { label: said.join(' · '), testId: 'agent-switch-divider' }
}

const interruptedTestId = (item: MarkerItem) =>
  item.reason === 'provider_idle' ? 'agent-inferred-interrupt-divider' : 'agent-interrupted-divider'

function stopPill(item: MarkerItem, name: string | undefined): Pill | undefined {
  const failure = markerFailure(item, { provider: name })
  if (!failure) return undefined
  const testId =
    item.marker === 'turn_interrupted' ? interruptedTestId(item) : STOP_TEST_IDS[item.marker]
  return { label: failure.tag, testId: testId ?? 'agent-marker-divider' }
}

export function markerPill(item: MarkerItem, providers: AgentProvider[], provider?: string): Pill {
  if (item.parts) return launchPill(item.parts, providers)
  const stop = stopPill(item, providers.find((p) => p.id === provider)?.displayName)
  if (stop) return stop
  const fallback = { label: item.detail || item.marker, testId: 'agent-marker-divider' }
  return FIXED_PILLS[item.marker] ?? BUILT_PILLS[item.marker]?.(item, providers) ?? fallback
}
