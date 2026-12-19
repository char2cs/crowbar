<<<<<<< HEAD:app/panes/src/features/agent/composer/choice-buttons.tsx
import { Button } from '@/components/ui/button/button'
import type { AgentChoiceOption } from '@/features/agent/api/choice/agent-choice-option'
import { ChoiceOptionKey } from '@/features/agent/composer/choice/option/choice-option-key'
import { optionLabel } from '@/features/agent/composer/choice/ask/ask-labels'
=======
import { Button } from '@/components/ui/button/button'
import type { AgentChoiceOption } from '@/features/agent/api/choice/agent-choice-option'
import { ChoiceOptionKey } from '@/features/agent/composer/choice/option/choice-option-key'
import { optionLabel } from '@/features/agent/composer/choice/ask/ask-labels'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/choice/option/choice-buttons.tsx

const ALLOW = 'allow'
const ROLE = { refuse: 'refuse', primary: 'primary', grant: 'grant' } as const

type Role = (typeof ROLE)[keyof typeof ROLE]

const refusing = (option: AgentChoiceOption) => option.kind === 'deny' || option.kind === 'decline'
const granting = (option: AgentChoiceOption) => !refusing(option) && option.kind !== ALLOW

function roleOf(option: AgentChoiceOption): Role {
  if (refusing(option)) return ROLE.refuse
  return option.kind === ALLOW ? ROLE.primary : ROLE.grant
}

function orderedOptions(options: AgentChoiceOption[]): AgentChoiceOption[] {
  return [
    ...options.filter(refusing),
    ...options.filter(granting),
    ...options.filter((option) => option.kind === ALLOW),
  ]
}

function labelFor(option: AgentChoiceOption, options: AgentChoiceOption[]): string {
  const plainAllow = option.kind === ALLOW && (!option.label || option.label === 'Allow')
  return plainAllow && options.some(granting) ? 'Allow once' : optionLabel(option)
}

interface ChoiceButtonProps {
  option: AgentChoiceOption
  label: string
  place: number
  keyed: boolean
  busy: boolean
  onPick: (option: AgentChoiceOption) => void
}

function ChoiceButton({ option, label, place, keyed, busy, onPick }: ChoiceButtonProps) {
  const role = roleOf(option)
  const primary = role === ROLE.primary
  return (
    <Button
      data-role={role}
      variant={primary ? 'default' : 'outline'}
      className={primary ? undefined : 'bg-background'}
      disabled={busy}
      tooltip={option.description || undefined}
      onClick={() => onPick(option)}
    >
      {label}
      {keyed && <ChoiceOptionKey place={place} />}
    </Button>
  )
}

export function ChoiceButtons({
  options,
  keyed = false,
  busy,
  onPick,
}: {
  options: AgentChoiceOption[]
  keyed?: boolean
  busy: boolean
  onPick: (option: AgentChoiceOption) => void
}) {
  return (
    <div className="rq-answers" data-testid="agent-choice-options">
      {orderedOptions(options).map((option) => (
        <ChoiceButton
          key={option.id}
          option={option}
          label={labelFor(option, options)}
          place={options.indexOf(option)}
          keyed={keyed}
          busy={busy}
          onPick={onPick}
        />
      ))}
    </div>
  )
}
