import type { ReactNode } from 'react'
<<<<<<< HEAD:app/panes/src/features/agent/composer/choice-question.tsx
import { Checkbox } from '@/components/ui/toggle/checkbox'
import { RadioGroup } from '@/components/ui/toggle/radio-group'
import { Radio } from '@/components/ui/toggle/radio'
import type { AgentChoiceOption } from '@/features/agent/api/choice/agent-choice-option'
import type { AgentChoiceQuestion } from '@/features/agent/api/choice/agent-choice-question'
import { ChoiceOptionKey } from '@/features/agent/composer/choice/option/choice-option-key'
import { optionLabel } from '@/features/agent/composer/choice/ask/ask-labels'
import { toggledPicks } from '@/features/agent/composer/choice/ask/question-picks'
=======
import { Checkbox } from '@/components/ui/toggle/checkbox'
import { RadioGroup } from '@/components/ui/toggle/radio-group'
import { Radio } from '@/components/ui/toggle/radio'
import type { AgentChoiceOption } from '@/features/agent/api/choice/agent-choice-option'
import type { AgentChoiceQuestion } from '@/features/agent/api/choice/agent-choice-question'
import { ChoiceOptionKey } from '@/features/agent/composer/choice/option/choice-option-key'
import { optionLabel } from '@/features/agent/composer/choice/ask/ask-labels'
import { toggledPicks } from '@/features/agent/composer/choice/ask/question-picks'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/choice/request/choice-question.tsx

const OPTIONS_TESTID = 'agent-choice-options'

interface ChoiceQuestionProps {
  question: AgentChoiceQuestion
  picked: string[]
  busy: boolean
  onPick: (optionIds: string[]) => void
}

interface OptionRowProps {
  option: AgentChoiceOption
  place: number
  children: ReactNode
}

function OptionRow({ option, place, children }: OptionRowProps) {
  return (
    <div className="rq-opt">
      <label>
        {children}
        <span>{optionLabel(option)}</span>
        <ChoiceOptionKey place={place} />
      </label>
      {option.description && <span className="rq-opt-desc">{option.description}</span>}
    </div>
  )
}

function MultiOptions({ question, picked, busy, onPick }: ChoiceQuestionProps) {
  const pickedIds = new Set(picked)
  return (
    <div className="rq-opts" data-testid={OPTIONS_TESTID}>
      {question.options.map((option, place) => (
        <OptionRow key={option.id} option={option} place={place}>
          <Checkbox
            checked={pickedIds.has(option.id)}
            disabled={busy}
            onChange={() => onPick(toggledPicks(picked, option.id))}
          />
        </OptionRow>
      ))}
    </div>
  )
}

function SingleOptions({ question, picked, busy, onPick }: ChoiceQuestionProps) {
  return (
    <RadioGroup
      className="rq-opts"
      data-testid={OPTIONS_TESTID}
      aria-label={question.text || question.title || 'Question'}
      value={picked[0] ?? ''}
      onValueChange={(value) => onPick([String(value)])}
    >
      {question.options.map((option, place) => (
        <OptionRow key={option.id} option={option} place={place}>
          <Radio value={option.id} disabled={busy} />
        </OptionRow>
      ))}
    </RadioGroup>
  )
}

export function ChoiceQuestion(props: ChoiceQuestionProps) {
  const { question } = props
  const heading = question.text || question.title || 'Question'
  return (
    <div className="rq-question" data-testid="agent-choice-question" data-question-id={question.id}>
      <span className="rq-qh">
        {heading}
        {question.multi && <span className="rq-qmulti">pick any</span>}
      </span>
      {question.multi ? <MultiOptions {...props} /> : <SingleOptions {...props} />}
    </div>
  )
}
