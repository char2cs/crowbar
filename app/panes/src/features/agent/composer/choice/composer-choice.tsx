import {
  useEffect,
  useRef,
  useState,
  type ComponentProps,
  type ReactNode,
  type RefObject,
} from 'react'
<<<<<<< HEAD:app/panes/src/features/agent/composer/composer-choice.tsx
import type { ToolFamily } from '@/features/agent/transcript/lib/tool/tool-family'
import { Button } from '@/components/ui/button/button'
import type { AgentChoice } from '@/features/agent/api/choice/agent-choice'
import { ChoiceButtons } from '@/features/agent/composer/choice/option/choice-buttons'
import { ChoiceForm } from '@/features/agent/composer/choice/request/choice-form'
import { ChoicePeeks } from '@/features/agent/composer/choice/option/choice-peeks'
import { ChoiceQuestion } from '@/features/agent/composer/choice/request/choice-question'
import { ChoiceReadOnly } from '@/features/agent/composer/choice/request/choice-read-only'
import { ChoiceRequest } from '@/features/agent/composer/choice/request/choice-request'
import { ChoiceRequestHead } from '@/features/agent/composer/choice/request/choice-request-head'
import { ChoiceStepper } from '@/features/agent/composer/choice/request/choice-stepper'
import { choiceDetail, describeChoice } from '@/features/agent/composer/choice/ask/ask-labels'
import { ACCEPT_OPTION, DECLINE_OPTION, formContent } from '@/features/agent/composer/choice/ask/ask-form'
=======
import type { ToolFamily } from '@/features/agent/transcript/lib/tool/tool-family'
import { Button } from '@/components/ui/button/button'
import type { AgentChoice } from '@/features/agent/api/choice/agent-choice'
import { ChoiceButtons } from '@/features/agent/composer/choice/option/choice-buttons'
import { ChoiceForm } from '@/features/agent/composer/choice/request/choice-form'
import { ChoicePeeks } from '@/features/agent/composer/choice/option/choice-peeks'
import { ChoiceQuestion } from '@/features/agent/composer/choice/request/choice-question'
import { ChoiceReadOnly } from '@/features/agent/composer/choice/request/choice-read-only'
import { ChoiceRequest } from '@/features/agent/composer/choice/request/choice-request'
import { ChoiceRequestHead } from '@/features/agent/composer/choice/request/choice-request-head'
import { ChoiceStepper } from '@/features/agent/composer/choice/request/choice-stepper'
import { choiceDetail, describeChoice } from '@/features/agent/composer/choice/ask/ask-labels'
import { ACCEPT_OPTION, DECLINE_OPTION, formContent } from '@/features/agent/composer/choice/ask/ask-form'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/choice/composer-choice.tsx
import {
  foldCode,
  foldedCue,
  requestView,
  type AskRequest,
} from '@/features/agent/composer/choice/ask/ask-request'
import { choiceFlow, type ChoiceFlow } from '@/features/agent/composer/choice/flow/choice-flow'
import type { RequestView } from '@/features/agent/composer/choice/flow/request-view'
import type { StepPosition } from '@/features/agent/composer/choice/option/step-position'
import { useChoiceCard } from '@/features/agent/composer/choice/use-choice-card'

type ChoiceCardState = ReturnType<typeof useChoiceCard>

interface CardProps {
  card: ChoiceCardState
}

interface ActionsProps extends CardProps {
  flow: ChoiceFlow
  onOpenTerminal?: () => void
}

function nothingFocused(): boolean {
  return !document.activeElement || document.activeElement === document.body
}

function useClaimFocus(scope: {
  cardRef: RefObject<HTMLDivElement | null>
  choiceId: string
  active: boolean
}) {
  const { cardRef, choiceId, active } = scope
  useEffect(() => {
    if (active && nothingFocused()) cardRef.current?.focus({ preventScroll: true })
  }, [cardRef, choiceId, active])
}

function KeyHint({ children }: { children: ReactNode }) {
  return (
    <kbd className="choice-key" aria-hidden="true">
      {children}
    </kbd>
  )
}

function OutlineButton(props: ComponentProps<typeof Button>) {
  return <Button variant="outline" className="bg-background" {...props} />
}

function TerminalLink({ onOpenTerminal }: { onOpenTerminal: () => void }) {
  return <OutlineButton onClick={onOpenTerminal}>Terminal</OutlineButton>
}

interface SubtitleScope {
  choice: AgentChoice
  toolTarget: string | undefined
  view: RequestView | null
  card: ChoiceCardState
  position: StepPosition | undefined
}

function subtitleOf({ choice, toolTarget, view, card, position }: SubtitleScope): string {
  if (view) return ''
  if (card.questions.length > 1 && position) {
    return `${card.step + 1} of ${card.questions.length} questions`
  }
  return choice.kind === 'elicitation' ? '' : choiceDetail(choice, toolTarget)
}

interface HeadProps {
  choice: AgentChoice
  family: ToolFamily | undefined
  view: RequestView | null
  subtitle: string
  stepping: StepPosition | undefined
}

function ChoiceHead({ choice, family, view, subtitle, stepping }: HeadProps) {
  const elicitation = choice.kind === 'elicitation'
  const heading = choice.kind === 'question' ? 'Question' : describeChoice(choice, family)
  return (
    <div className="rq-head">
      <div className="rq-titles">
        <span className={elicitation ? 'rq-msg' : 'rq-title'} role="alert">
          {heading}
        </span>
        {view && <ChoiceRequestHead view={view} />}
        {subtitle && (
          <span className="rq-sub" data-testid="agent-choice-detail">
            {subtitle}
          </span>
        )}
      </div>
      {stepping && <ChoiceStepper {...stepping} />}
    </div>
  )
}

function QuestionPane({ card }: CardProps) {
  const { question, picks, busy, state, update } = card
  if (!card.canAnswerHere || !question) return null
  const pick = (optionIds: string[]) =>
    update({ byQuestion: { ...state.byQuestion, [question.id]: optionIds } })
  return (
    <ChoiceQuestion
      key={question.id}
      question={question}
      picked={picks}
      busy={busy}
      onPick={pick}
    />
  )
}

function FormPane({ card }: CardProps) {
  const { fields, values, busy, state, update } = card
  const hidden = !card.canAnswerHere || state.unsupportedHere
  if (hidden || !fields) return null
  return (
    <ChoiceForm
      fields={fields}
      values={values}
      shown={new Set(state.shown)}
      busy={busy}
      onChange={(key, value) => update({ values: { ...values, [key]: value } })}
      onLeave={(key) => update({ shown: [...new Set([...state.shown, key])] })}
    />
  )
}

function TerminalNote({ card }: CardProps) {
  const formUnavailable = !card.canAnswerHere || card.state.unsupportedHere
  if (!card.needsTerminal || formUnavailable) return null
  return <p className="rq-note">This form can only be filled in the terminal.</p>
}

interface BodyProps extends CardProps {
  choice: AgentChoice
  view: RequestView | null
  expanded: boolean
  onExpand: () => void
}

function ChoiceBody({ choice, card, view, expanded, onExpand }: BodyProps) {
  return (
    <div className="rq-body">
      {view && <ChoiceRequest view={view} expanded={expanded} onExpand={onExpand} />}
      <QuestionPane card={card} />
      <FormPane card={card} />
      <TerminalNote card={card} />
      {!card.canAnswerHere && (
        <ChoiceReadOnly options={choice.options} questions={card.questions} />
      )}
    </div>
  )
}

interface NoticesProps extends CardProps {
  providerLabel: string
  hiddenCue: string
}

function ChoiceNotices({ card, providerLabel, hiddenCue }: NoticesProps) {
  const { state, terminalOnly } = card
  return (
    <>
      {hiddenCue && (
        <span className="rq-hint warn" data-testid="agent-choice-hidden-lines">
          {hiddenCue}
        </span>
      )}
      {state.sent && (
        <span className="rq-hint" data-testid="agent-choice-sent">
          Answer sent. Waiting for {providerLabel} to confirm it.
        </span>
      )}
      {state.error && !terminalOnly && (
        <p className="rq-error" role="alert" data-testid="agent-choice-error" data-selectable>
          {state.error}
        </p>
      )}
    </>
  )
}

function LeadingAction({ card, flow }: ActionsProps) {
  const { busy, step, update } = card
  if (!flow.ownsSteps && step > 0) {
    return (
      <OutlineButton disabled={busy} onClick={() => update({ step: step - 1 })}>
        Back
      </OutlineButton>
    )
  }
  if (!flow.skip) return null
  return (
    <OutlineButton disabled={busy} onClick={flow.skip}>
      Skip
    </OutlineButton>
  )
}

function ForwardAction({ card }: CardProps) {
  const { busy, answered, allPicks, picks, step, questions, send, update } = card
  if (card.lastStep) {
    return (
      <Button disabled={busy || !answered} onClick={() => void send(allPicks)}>
        {questions.length > 1 ? 'Send answers' : 'Send answer'}
      </Button>
    )
  }
  return (
    <Button disabled={busy || picks.length === 0} onClick={() => update({ step: step + 1 })}>
      Next
      <KeyHint>↵</KeyHint>
    </Button>
  )
}

function StepActions({ card, flow }: ActionsProps) {
  return (
    <>
      <LeadingAction card={card} flow={flow} />
      <span className="rq-grow" />
      <ForwardAction card={card} />
    </>
  )
}

function FormActions({
  card,
  fields,
}: CardProps & { fields: NonNullable<ChoiceCardState['fields']> }) {
  const { busy, formError, values, send } = card
  return (
    <>
      <OutlineButton data-role="refuse" disabled={busy} onClick={() => void send([DECLINE_OPTION])}>
        Decline
        <KeyHint>esc</KeyHint>
      </OutlineButton>
      <span className="rq-grow" />
      {formError && <span className="rq-field-error">{formError}</span>}
      <Button
        disabled={busy || formError !== ''}
        onClick={() => void send([ACCEPT_OPTION], formContent(fields, values))}
      >
        Submit
        <KeyHint>↵</KeyHint>
      </Button>
    </>
  )
}

function AnswerActions({ card, onOpenTerminal }: Omit<ActionsProps, 'flow'>) {
  if (card.fields) return <FormActions card={card} fields={card.fields} />
  return (
    <>
      <ChoiceButtons
        options={card.controls}
        keyed={card.flat}
        busy={card.busy}
        onPick={(option) => void card.send([option.id])}
      />
      {card.needsTerminal && onOpenTerminal && <TerminalLink onOpenTerminal={onOpenTerminal} />}
    </>
  )
}

function ChoiceActions({ card, flow, onOpenTerminal }: ActionsProps) {
  if (card.terminalOnly && !onOpenTerminal) return null
  return (
    <div className="rq-acts">
      {card.terminalOnly && onOpenTerminal && <TerminalLink onOpenTerminal={onOpenTerminal} />}
      {!card.terminalOnly && card.question && <StepActions card={card} flow={flow} />}
      {!card.terminalOnly && !card.question && (
        <AnswerActions card={card} onOpenTerminal={onOpenTerminal} />
      )}
    </div>
  )
}

interface ComposerChoiceProps {
  wsId: string
  chatId: string
  choice: AgentChoice
  toolTarget?: string
  providerLabel: string
  onOpenTerminal?: () => void
  request?: AskRequest
  family?: ToolFamily
  active?: boolean
  position?: StepPosition
}

interface FrameProps extends CardProps {
  frameRef: RefObject<HTMLDivElement | null>
  choice: AgentChoice
  providerLabel: string
  active: boolean
  children: ReactNode
}

function ChoiceFrame({ frameRef, choice, card, providerLabel, active, children }: FrameProps) {
  return (
    <div
      ref={frameRef}
      className="request"
      role="group"
      aria-label={`${providerLabel} is waiting for your answer`}
      hidden={!active}
      data-testid="agent-choice-prompt"
      data-choice-id={choice.id}
      data-choice-kind={choice.kind}
      data-answerable={String(card.answerable)}
      tabIndex={0}
      onKeyDown={card.onKeyDown}
    >
      {children}
    </div>
  )
}

export function ComposerChoice(props: ComposerChoiceProps) {
  const { choice, providerLabel, request, family, onOpenTerminal, position, active = true } = props
  const frameRef = useRef<HTMLDivElement>(null)
  const [expandedId, setExpandedId] = useState<string | null>(null)
  useClaimFocus({ cardRef: frameRef, choiceId: choice.id, active })
  const card = useChoiceCard({ wsId: props.wsId, chatId: props.chatId, choice, active })
  const goToStep = (step: number) => card.update({ step })
  const questionCount = card.questions.length
  const flow = choiceFlow({ position, questionCount, step: card.step, goToStep })
  const view = request && choice.kind === 'tool_permission' ? requestView(request) : null
  const expanded = expandedId === choice.id
  const hiddenCue = view && !expanded ? foldedCue(foldCode(view.code)) : ''
  const subtitle = subtitleOf({ choice, toolTarget: props.toolTarget, view, card, position })
  const frame = { frameRef, choice, card, providerLabel, active }
  return (
    <ChoiceFrame {...frame}>
      <ChoicePeeks ahead={flow.ahead} />
      <div className="rq-box">
        <ChoiceHead
          choice={choice}
          family={family}
          view={view}
          subtitle={subtitle}
          stepping={flow.stepping}
        />
        <ChoiceBody
          choice={choice}
          card={card}
          view={view}
          expanded={expanded}
          onExpand={() => setExpandedId(choice.id)}
        />
        <ChoiceNotices card={card} providerLabel={providerLabel} hiddenCue={hiddenCue} />
        <ChoiceActions card={card} flow={flow} onOpenTerminal={onOpenTerminal} />
      </div>
    </ChoiceFrame>
  )
}
