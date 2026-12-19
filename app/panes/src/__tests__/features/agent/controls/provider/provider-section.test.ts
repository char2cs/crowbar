import { describe, expect, it } from 'vitest'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { buildSections } from '@/features/agent/controls/provider/provider-section'

const claude = { id: 'claude', displayName: 'Claude', models: ['sonnet', 'opus'] } as AgentProvider
const codex = { id: 'codex', displayName: 'Codex', models: ['gpt-5', 'o3'] } as AgentProvider
const bare = { id: 'bare', displayName: 'Bare' } as AgentProvider

describe('buildSections', () => {
  it('lists every model of every provider for an empty query', () => {
    const sections = buildSections([claude, codex], '', { model: '' })
    expect(sections.map((s) => s.rows.map((r) => r.model))).toEqual([
      ['sonnet', 'opus'],
      ['gpt-5', 'o3'],
    ])
  })

  it.each([
    { query: 'opu', sections: ['claude'], models: ['opus'] },
    { query: 'cod', sections: ['codex'], models: ['gpt-5', 'o3'] },
    { query: 'zzz', sections: [], models: [] },
  ])('narrows to $sections for "$query"', ({ query, sections, models }) => {
    const built = buildSections([claude, codex], query, { model: '' })
    expect(built.map((s) => s.provider.id)).toEqual(sections)
    expect(built.flatMap((s) => s.rows.map((r) => r.model))).toEqual(models)
  })

  it('counts rows across sections so a highlight can span them', () => {
    const sections = buildSections([claude, bare, codex], '', { model: '' })
    expect(sections.map((s) => s.start)).toEqual([0, 2])
  })

  it('marks only the selected provider’s selected model as picked', () => {
    const sections = buildSections([claude, codex], '', { provider: claude, model: 'opus' })
    const picked = sections.flatMap((s) => s.rows.filter((r) => r.picked).map((r) => r.model))
    expect(picked).toEqual(['opus'])
  })
})
