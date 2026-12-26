import type { AgentChoiceOption } from '@/features/agent/api/choice/agent-choice-option'
import type { AgentChoiceQuestion } from '@/features/agent/api/choice/agent-choice-question'
import { optionLabel } from '@/features/agent/composer/choice/ask/ask-labels'

export function ChoiceReadOnly({
  options,
  questions,
}: {
  options: AgentChoiceOption[]
  questions: AgentChoiceQuestion[]
}) {
  const listed: AgentChoiceOption[] = [...options, ...questions.flatMap((q) => q.options)]
  if (listed.length === 0) return null
  return (
    <>
      <p className="rq-note">Answer this in the terminal. It offers:</p>
      <ul className="rq-readonly" data-testid="agent-choice-options-readonly">
        {listed.map((option) => (
          <li key={option.id}>
            {optionLabel(option)}
            {option.description ? ` — ${option.description}` : ''}
          </li>
        ))}
      </ul>
    </>
  )
}
