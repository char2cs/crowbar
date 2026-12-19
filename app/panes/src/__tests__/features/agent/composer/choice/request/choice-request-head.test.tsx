import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import type { CodeLine } from '@/features/agent/composer/code/code-line'
import type { RequestView } from '@/features/agent/composer/choice/flow/request-view'
import { ChoiceRequestHead } from '@/features/agent/composer/choice/request/choice-request-head'

const lines = (...tones: CodeLine['tone'][]): CodeLine[] =>
  tones.map((tone, index) => ({ text: `l${index}`, tone }))

describe('ChoiceRequestHead', () => {
  it.each<[string, RequestView]>([
    ['no server and no head', { code: lines('add') }],
    ['an empty server and head', { server: '', head: '', code: [] }],
  ])('draws nothing for %s', (_, view) => {
    const { container } = render(<ChoiceRequestHead view={view} />)

    expect(container).toBeEmptyDOMElement()
  })

  it.each<[string, RequestView, string]>([
    ['a head alone', { head: 'a.ts', code: [] }, 'a.ts'],
    ['a server and a head', { server: 'echo', head: 'shout', code: [] }, 'echo · shout'],
    ['a server alone', { server: 'echo', code: [] }, 'echo ·'],
  ])('names %s', (_, view, text) => {
    render(<ChoiceRequestHead view={view} />)

    expect(screen.getByTestId('agent-choice-detail')).toHaveTextContent(text)
  })

  it.each<[string, CodeLine[], string]>([
    ['added and removed lines', lines('add', 'add', 'del', 'ctx'), '+2 −1'],
    ['only added lines', lines('add'), '+1 −0'],
  ])('counts %s', (_, code, counts) => {
    render(<ChoiceRequestHead view={{ head: 'a.ts', code }} />)

    expect(screen.getByTestId('agent-choice-detail')).toHaveTextContent(counts)
  })

  it('shows no counts when nothing changed', () => {
    render(<ChoiceRequestHead view={{ head: 'a.ts', code: lines('ctx') }} />)

    expect(screen.getByTestId('agent-choice-detail')).not.toHaveTextContent('+0')
  })
})
