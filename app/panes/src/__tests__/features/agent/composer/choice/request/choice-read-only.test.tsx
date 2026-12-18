import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import type { AgentChoiceOption } from '@/features/agent/api/choice/agent-choice-option'
import type { AgentChoiceQuestion } from '@/features/agent/api/choice/agent-choice-question'
import { ChoiceReadOnly } from '@/features/agent/composer/choice/request/choice-read-only'

const allow: AgentChoiceOption = { id: 'a', kind: 'allow', description: 'Run it once' }
const answer: AgentChoiceOption = { id: 'b', kind: 'answer', label: 'Blue' }
const question: AgentChoiceQuestion = {
  id: 'q1',
  title: 'Colour',
  text: 'Pick one',
  multi: false,
  options: [answer],
}

describe('ChoiceReadOnly', () => {
  it('lists nothing when the request offers no options', () => {
    const { container } = render(
      <ChoiceReadOnly options={[]} questions={[{ ...question, options: [] }]} />,
    )

    expect(container).toBeEmptyDOMElement()
  })

  it.each([
    ['its options', [allow], [], ['Allow — Run it once']],
    ['its question options', [], [question], ['Blue']],
    ['both, options first', [allow], [question], ['Allow — Run it once', 'Blue']],
  ])('points to the terminal and lists %s', (_, options, questions, labels) => {
    render(<ChoiceReadOnly options={options} questions={questions} />)

    expect(screen.getByText(/answer this in the terminal/i)).toBeInTheDocument()
    expect(screen.getAllByRole('listitem').map((item) => item.textContent)).toEqual(labels)
  })
})
