import { useEffect, useEffectEvent, useMemo, useState, type KeyboardEvent } from 'react'
<<<<<<< HEAD:app/panes/src/features/agent/composer/use-choice-card.ts
import { answerChoice } from '@/features/agent/api/chat/agent-chat-commands'
import type { AgentChoice } from '@/features/agent/api/choice/agent-choice'
import type { AgentChoiceOption } from '@/features/agent/api/choice/agent-choice-option'
import type { AgentChoiceQuestion } from '@/features/agent/api/choice/agent-choice-question'
import { choiceQuestions } from '@/features/agent/composer/choice/ask/ask-labels'
import { ApiError } from '@/lib/errors/problem/api-error'
import { actionErrorMessage } from '@/features/hosts/lib/failure/host-failure-notice'
=======
import { answerChoice } from '@/features/agent/api/chat/agent-chat-commands'
import type { AgentChoice } from '@/features/agent/api/choice/agent-choice'
import type { AgentChoiceOption } from '@/features/agent/api/choice/agent-choice-option'
import type { AgentChoiceQuestion } from '@/features/agent/api/choice/agent-choice-question'
import { choiceQuestions } from '@/features/agent/composer/choice/ask/ask-labels'
import { ApiError } from '@/lib/errors/problem/api-error'
import { actionErrorMessage } from '@/features/hosts/lib/failure/host-failure-notice'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/choice/use-choice-card.ts
import {
  ACCEPT_OPTION,
  DECLINE_OPTION,
  fieldError,
  formContent,
  initialValues,
  parseForm,
<<<<<<< HEAD:app/panes/src/features/agent/composer/use-choice-card.ts
} from '@/features/agent/composer/choice/ask/ask-form'
import type { FormField } from '@/features/agent/composer/choice/flow/form-field'
import type { FormValues } from '@/features/agent/composer/choice/flow/form-values'
import { digitIndex, toggledPicks } from '@/features/agent/composer/choice/ask/question-picks'
import { isImeKey } from '@/lib/keyboard/is-ime-key'
=======
} from '@/features/agent/composer/choice/ask/ask-form'
import type { FormField } from '@/features/agent/composer/choice/flow/form-field'
import type { FormValues } from '@/features/agent/composer/choice/flow/form-values'
import { digitIndex, toggledPicks } from '@/features/agent/composer/choice/ask/question-picks'
import { isImeKey } from '@/lib/keyboard/is-ime-key'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/choice/use-choice-card.ts

const ENTER = 'Enter'
const ESCAPE = 'Escape'
const STATUS_UNSUPPORTED = 400
const STATUS_GATE_CLOSED = 409

type CardState = {
  choiceId: string
  byQuestion: Record<string, string[]>
  step: number
  values: FormValues | null
  shown: string[]
  sending: boolean
  sent: boolean
  error: string
  gateClosed: boolean
  unsupportedHere: boolean
}

type UpdateCard = (patch: Partial<CardState>) => void
const KEY_SOURCE = { card: 'card', page: 'page' } as const

type KeySource = (typeof KEY_SOURCE)[keyof typeof KEY_SOURCE]

function freshCard(choiceId: string): CardState {
  return {
    choiceId,
    byQuestion: {},
    step: 0,
    values: null,
    shown: [],
    sending: false,
    sent: false,
    error: '',
    gateClosed: false,
    unsupportedHere: false,
  }
}

function useCardState(choiceId: string) {
  const [stored, setStored] = useState<CardState>(() => freshCard(choiceId))
  const state = stored.choiceId === choiceId ? stored : freshCard(choiceId)
  const update: UpdateCard = (patch) =>
    setStored((current) => ({
      ...(current.choiceId === choiceId ? current : freshCard(choiceId)),
      ...patch,
      choiceId,
    }))
  return { state, update }
}

function keyedOption(controls: AgentChoiceOption[], key: string) {
  if (key === ENTER) return controls.find((option) => option.kind === 'allow')
  const index = digitIndex(key)
  return index === undefined ? undefined : controls[index]
}

function failurePatch(failure: unknown): Partial<CardState> {
  const status = failure instanceof ApiError ? failure.status : undefined
  return {
    sending: false,
    error: actionErrorMessage(failure, String(failure)),
    gateClosed: status === STATUS_GATE_CLOSED,
    unsupportedHere: status === STATUS_UNSUPPORTED,
  }
}

interface AnswerScope {
  wsId: string
  chatId: string
  choiceId: string
  update: UpdateCard
}

async function submitAnswer(scope: AnswerScope, optionIds: string[], content?: unknown) {
  const { wsId, chatId, choiceId, update } = scope
  update({ error: '', sending: true })
  try {
    await answerChoice(wsId, chatId, choiceId, content ? { optionIds, content } : { optionIds })
    update({ sent: true, sending: false })
  } catch (failure) {
    update(failurePatch(failure))
  }
}

function firstFieldError(fields: FormField[] | null, values: FormValues): string {
  return fields?.map((field) => fieldError(field, values[field.key])).find(Boolean) ?? ''
}

interface ShapeScope {
  choice: AgentChoice
  state: CardState
  fields: FormField[] | null
  isElicitation: boolean
}

function choiceShape({ choice, state, fields, isElicitation }: ShapeScope) {
  const questions = choiceQuestions(choice)
  const answerable = choice.answerable && !state.gateClosed
  const controls: AgentChoiceOption[] = isElicitation
    ? [{ id: DECLINE_OPTION, kind: DECLINE_OPTION, label: 'Decline' }]
    : choice.options
  const canAnswerHere = answerable && (questions.length > 0 || controls.length > 0)
  const freeFlat = questions.length === 0 && !isElicitation
  return {
    answerable,
    questions,
    controls,
    canAnswerHere,
    terminalOnly: !canAnswerHere || state.unsupportedHere,
    needsTerminal: isElicitation && !fields,
    busy: state.sending || state.sent,
    flat: canAnswerHere && !state.unsupportedHere && freeFlat,
  }
}

function questionProgress(questions: AgentChoiceQuestion[], state: CardState) {
  const step = Math.min(state.step, Math.max(questions.length - 1, 0))
  const question = questions[step]
  const picked = (id: string) => state.byQuestion[id] ?? []
  return {
    step,
    lastStep: step >= questions.length - 1,
    question,
    picks: question ? picked(question.id) : [],
    answered: questions.every((q) => picked(q.id).length > 0),
    allPicks: questions.flatMap((q) => picked(q.id)),
  }
}

type Shape = ReturnType<typeof choiceShape>
type Progress = ReturnType<typeof questionProgress>

interface KeyScope extends Shape, Progress {
  active: boolean
  state: CardState
  update: UpdateCard
  send: (optionIds: string[], content?: unknown) => Promise<void>
  fields: FormField[] | null
  values: FormValues
  formError: string
}

function confirmQuestion(scope: KeyScope, event: globalThis.KeyboardEvent) {
  if (scope.picks.length === 0) return
  event.preventDefault()
  const advances = !scope.lastStep
  if (advances) scope.update({ step: scope.step + 1 })
  if (!advances && scope.answered) void scope.send(scope.allPicks)
}

function pickQuestionOption(scope: KeyScope, event: globalThis.KeyboardEvent) {
  const { question, picks, state, update } = scope
  const index = digitIndex(event.key)
  const option = index === undefined ? undefined : question?.options[index]
  if (!question || !option) return
  event.preventDefault()
  const next = question.multi ? toggledPicks(picks, option.id) : [option.id]
  update({ byQuestion: { ...state.byQuestion, [question.id]: next } })
}

function pickFlatOption(scope: KeyScope, event: globalThis.KeyboardEvent) {
  if (!scope.flat) return
  const picked = keyedOption(scope.controls, event.key)
  if (!picked) return
  event.preventDefault()
  void scope.send([picked.id])
}

function ignoresKey(scope: KeyScope, event: globalThis.KeyboardEvent, source: KeySource): boolean {
  const idle = !scope.active || scope.busy
  const held = event.repeat || event.isComposing
  const modified = event.metaKey || event.ctrlKey || event.altKey
  const pageEnter = source === KEY_SOURCE.page && event.key === ENTER
  return idle || held || modified || pageEnter
}

function pickByKey(scope: KeyScope, event: globalThis.KeyboardEvent, source: KeySource) {
  if (ignoresKey(scope, event, source)) return
  if (scope.canAnswerHere && scope.question) {
    if (event.key === ENTER) return confirmQuestion(scope, event)
    return pickQuestionOption(scope, event)
  }
  pickFlatOption(scope, event)
}

function answerForm(scope: KeyScope, fields: FormField[], event: KeyboardEvent<HTMLDivElement>) {
  if (event.key === ESCAPE) {
    event.preventDefault()
    void scope.send([DECLINE_OPTION])
    return
  }
  const submits = event.key === ENTER && event.target instanceof HTMLInputElement
  if (!submits || scope.formError) return
  event.preventDefault()
  void scope.send([ACCEPT_OPTION], formContent(fields, scope.values))
}

function handleCardKey(scope: KeyScope, event: KeyboardEvent<HTMLDivElement>) {
  if (event.target === event.currentTarget)
    return pickByKey(scope, event.nativeEvent, KEY_SOURCE.card)
  const { fields } = scope
  const inert = !scope.active || scope.busy || scope.state.unsupportedHere
  if (inert || !fields) return
  if (isImeKey(event.nativeEvent)) return
  answerForm(scope, fields, event)
}

function useChoiceKeys(scope: KeyScope) {
  const onPageKey = useEffectEvent((event: globalThis.KeyboardEvent) => {
    const onBody = event.target === document.body
    const nothingFocused = onBody && document.activeElement === document.body
    if (nothingFocused) pickByKey(scope, event, KEY_SOURCE.page)
  })
  useEffect(() => {
    window.addEventListener('keydown', onPageKey)
    return () => window.removeEventListener('keydown', onPageKey)
  }, [])
  return (event: KeyboardEvent<HTMLDivElement>) => handleCardKey(scope, event)
}

export function useChoiceCard({
  wsId,
  chatId,
  choice,
  active,
}: {
  wsId: string
  chatId: string
  choice: AgentChoice
  active: boolean
}) {
  const { state, update } = useCardState(choice.id)
  const isElicitation = choice.options.length === 0 && choice.kind === 'elicitation'
  const fields = useMemo(
    () => (isElicitation ? parseForm(choice.schema) : null),
    [isElicitation, choice.schema],
  )
  const values = state.values ?? (fields ? initialValues(fields) : {})
  const formError = firstFieldError(fields, values)
  const shape = choiceShape({ choice, state, fields, isElicitation })
  const progress = questionProgress(shape.questions, state)
  const send = (optionIds: string[], content?: unknown) =>
    submitAnswer({ wsId, chatId, choiceId: choice.id, update }, optionIds, content)
  const keys = { active, state, update, send, fields, values, formError }
  const onKeyDown = useChoiceKeys({ ...shape, ...progress, ...keys })
  return { state, update, fields, values, formError, send, onKeyDown, ...shape, ...progress }
}
