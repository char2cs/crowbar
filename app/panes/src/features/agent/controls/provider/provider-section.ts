import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { fuzzyScore } from '@/features/agent/controls/model/agent-selection-search'

interface ModelRow {
  model: string
  picked: boolean
  score: number
}

export interface ProviderSection {
  provider: AgentProvider
  rows: ModelRow[]
  start: number
}

interface Selection {
  provider?: AgentProvider
  model: string
}

function modelRows(candidate: AgentProvider, query: string, selection: Selection): ModelRow[] {
  const sectionScore = fuzzyScore(query, candidate.displayName)
  return (candidate.models ?? []).flatMap((model) => {
    const score = sectionScore > 0 ? Math.max(sectionScore, 1) : fuzzyScore(query, model)
    const picked = candidate.id === selection.provider?.id && model === selection.model
    return score > 0 ? [{ model, picked, score }] : []
  })
}

export function buildSections(
  providers: AgentProvider[],
  query: string,
  selection: Selection,
): ProviderSection[] {
  const withRows = providers.flatMap((provider) => {
    const rows = modelRows(provider, query, selection)
    return rows.length > 0 ? [{ provider, rows }] : []
  })
  return withRows.map((section, index) => ({
    ...section,
    start: withRows.slice(0, index).reduce((count, earlier) => count + earlier.rows.length, 0),
  }))
}
