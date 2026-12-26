import { useState } from 'react'
import { CaretDownIcon, CaretUpIcon } from '@phosphor-icons/react'
import type { AgentChoice } from '@/features/agent/api/choice/agent-choice'
import { describeChoice, optionLabel } from '@/features/agent/composer/choice/ask/ask-labels'

const CARET_PX = 12
const ALLOWED = 'allowed'
const NOT_ANSWERED = 'not answered'

type Outcome = typeof ALLOWED | 'denied' | 'timed out' | typeof NOT_ANSWERED

interface Verdict {
  outcome: Outcome
  words: string
}

const BY_RESOLUTION: Record<string, Verdict> = {
  proceeded: { outcome: NOT_ANSWERED, words: 'Not answered here' },
  refused: { outcome: 'timed out', words: 'Timed out' },
  abandoned: { outcome: NOT_ANSWERED, words: 'Not answered' },
}

const ORDER: Outcome[] = [ALLOWED, 'denied', 'timed out', NOT_ANSWERED]
const UNANSWERED: Outcome[] = ['timed out', NOT_ANSWERED]

function pickedOption(choice: AgentChoice) {
  const picked = new Set(choice.answeredOptionIds)
  return choice.options.find((option) => picked.has(option.id))
}

function optionVerdict(choice: AgentChoice): Verdict | null {
  const option = pickedOption(choice)
  if (!option) return null
  if (option.kind === 'deny') return { outcome: 'denied', words: 'Denied' }
  if (option.kind !== 'allow') return null
  return { outcome: ALLOWED, words: optionLabel(option).replace(/^Allow\b/, 'Allowed') }
}

function resolutionVerdict(resolution: string | undefined): Verdict | undefined {
  return resolution !== undefined && Object.hasOwn(BY_RESOLUTION, resolution)
    ? BY_RESOLUTION[resolution]
    : undefined
}

function verdict(choice: AgentChoice): Verdict | null {
  return resolutionVerdict(choice.resolution) ?? optionVerdict(choice)
}

function split(verdicts: (Verdict | null)[]): string {
  return ORDER.map(
    (outcome) => [outcome, verdicts.filter((v) => v?.outcome === outcome).length] as const,
  )
    .filter(([, n]) => n > 0)
    .map(([outcome, n]) => `${n} ${outcome}`)
    .join(' · ')
}

const clock = (at?: string) =>
  at
    ? new Date(at).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', hour12: false })
    : ''

function ResolvedRow({ choice, found }: { choice: AgentChoice; found: Verdict | null }) {
  return (
    <li className="rq-hrow">
      <span className="rq-hverdict" data-outcome={found?.outcome}>
        {found?.words ?? 'Answered'}
      </span>
      <span className="rq-hwhat">{choice.toolName || describeChoice(choice)}</span>
      <span className="rq-htime">{clock(choice.resolvedAt)}</span>
    </li>
  )
}

function ResolvedList({
  choices,
  verdicts,
}: {
  choices: AgentChoice[]
  verdicts: (Verdict | null)[]
}) {
  return (
    <ul className="rq-hrows">
      {choices.map((choice, i) => (
        <ResolvedRow key={choice.id} choice={choice} found={verdicts[i] ?? null} />
      ))}
    </ul>
  )
}

export function ResolvedTray({ choices }: { choices: AgentChoice[] }) {
  const [open, setOpen] = useState(false)
  if (choices.length === 0) return null
  const verdicts = choices.map(verdict)
  const unanswered = verdicts.some((v) => v && UNANSWERED.includes(v.outcome))
  const noun = choices.length === 1 ? 'request' : 'requests'
  return (
    <section className="tray-section rq-hist" data-testid="agent-resolved-tray">
      <button
        type="button"
        className="rq-hsum"
        aria-expanded={open}
        onClick={() => setOpen((o) => !o)}
      >
        <span className="rq-hsum-text">
          <b>
            {choices.length} {noun} {unanswered ? 'closed' : 'answered'}
          </b>
          <span className="rq-hsum-split">{split(verdicts)}</span>
        </span>
        <span className="rq-hsum-toggle">
          {open ? 'Hide' : 'Show'}
          {open ? <CaretUpIcon size={CARET_PX} /> : <CaretDownIcon size={CARET_PX} />}
        </span>
      </button>
      {open && <ResolvedList choices={choices} verdicts={verdicts} />}
    </section>
  )
}
