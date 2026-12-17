import type { AgentProvider } from '@/features/agent/api/agent-providers-api'
import { fuzzyScore } from '@/features/agent/controls/agent-selection-search'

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
  return (candidate.models ?? [])
    .map((model) => ({
      model,
      picked: candidate.id === selection.provider?.id && model === selection.model,
      score: sectionScore > 0 ? Math.max(sectionScore, 1) : fuzzyScore(query, model),
    }))
    .filter((row) => row.score > 0)
}

export function buildSections(
  providers: AgentProvider[],
  query: string,
  selection: Selection,
): ProviderSection[] {
  const withRows = providers
    .map((provider) => ({ provider, rows: modelRows(provider, query, selection) }))
    .filter((section) => section.rows.length > 0)
  return withRows.map((section, index) => ({
    ...section,
    start: withRows.slice(0, index).reduce((count, earlier) => count + earlier.rows.length, 0),
  }))
}
