import type { KeyboardEvent } from 'react'
import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { answerChoice } from '@/features/agent/api/chat/agent-chat-commands'
import type { AgentChoice } from '@/features/agent/api/choice/agent-choice'
import type { AgentChoiceOption } from '@/features/agent/api/choice/agent-choice-option'
import { useChoiceCard } from '@/features/agent/composer/choice/use-choice-card'
import { ApiError } from '@/lib/errors/problem/api-error'

vi.mock('@/features/agent/api/chat/agent-chat-commands', () => ({ answerChoice: vi.fn() }))

const STATUS_UNSUPPORTED = 400
const STATUS_GATE_CLOSED = 409
const ALLOW: AgentChoiceOption = { id: 'a', kind: 'allow' }
const DENY: AgentChoiceOption = { id: 'd', kind: 'deny' }
const COLOURS: AgentChoiceOption[] = [
  { id: 'red', kind: 'answer' },
  { id: 'blue', kind: 'answer' },
]

const choice = (patch: Partial<AgentChoice>): AgentChoice => ({
  id: 'ch1',
  turnId: 't1',
  seq: 1,
  kind: 'tool_permission',
  options: [DENY, ALLOW],
  pending: true,
  answerable: true,
  at: '2026-01-01T00:00:00Z',
  ...patch,
})

const FORM = JSON.stringify({
  type: 'object',
  required: ['name'],
  properties: { name: { type: 'string', title: 'Name' } },
})

const asked = (options: AgentChoiceOption[], multi = false): Partial<AgentChoice> => ({
  kind: 'question',
  options,
  multi,
})

function mount(patch: Partial<AgentChoice> = {}, active = true) {
  return renderHook(
    (props: { choice: AgentChoice }) =>
      useChoiceCard({ wsId: 'w1', chatId: 'c1', choice: props.choice, active }),
    { initialProps: { choice: choice(patch) } },
  )
}

function cardKey(key: string, init: KeyboardEventInit = {}, target?: HTMLElement) {
  const card = document.createElement('div')
  const nativeEvent = new KeyboardEvent('keydown', { key, ...init })
  const preventDefault = vi.fn()
  const event = { key, target: target ?? card, currentTarget: card, nativeEvent, preventDefault }
  return { event: event as unknown as KeyboardEvent<HTMLDivElement>, preventDefault }
}

function press(hook: ReturnType<typeof mount>, key: string, init: KeyboardEventInit = {}) {
  const { event } = cardKey(key, init)
  act(() => hook.result.current.onKeyDown(event))
}

function pageKey(key: string) {
  act(() => {
    document.body.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true }))
  })
}

beforeEach(() => {
  localStorage.clear()
  vi.mocked(answerChoice).mockReset()
  vi.mocked(answerChoice).mockResolvedValue(undefined)
})

describe('useChoiceCard answering', () => {
  it('sends the answer and marks the card sent', async () => {
    const hook = mount()

    await act(() => hook.result.current.send(['a']))

    expect(answerChoice).toHaveBeenCalledWith('w1', 'c1', 'ch1', { optionIds: ['a'] })
    expect(hook.result.current.state).toMatchObject({ sent: true, sending: false, error: '' })
    expect(hook.result.current.busy).toBe(true)
  })

  it('sends form content along with the option when there is some', async () => {
    const hook = mount()

    await act(() => hook.result.current.send(['accept'], { name: 'x' }))

    expect(answerChoice).toHaveBeenCalledWith('w1', 'c1', 'ch1', {
      optionIds: ['accept'],
      content: { name: 'x' },
    })
  })

  it.each([
    [
      'a closed gate',
      new ApiError('gone', STATUS_GATE_CLOSED),
      { gateClosed: true, unsupportedHere: false },
    ],
    [
      'an unsupported answer',
      new ApiError('no', STATUS_UNSUPPORTED),
      { gateClosed: false, unsupportedHere: true },
    ],
    ['any other failure', new Error('boom'), { gateClosed: false, unsupportedHere: false }],
  ])('records %s and lets the person try again', async (_, failure, flags) => {
    vi.mocked(answerChoice).mockRejectedValue(failure)
    const hook = mount()

    await act(() => hook.result.current.send(['a']))

    expect(hook.result.current.state).toMatchObject({ sending: false, sent: false, ...flags })
    expect(hook.result.current.state.error).not.toBe('')
    expect(hook.result.current.busy).toBe(false)
  })

  it('starts fresh when another choice takes the card', async () => {
    const hook = mount()
    await act(() => hook.result.current.send(['a']))

    hook.rerender({ choice: choice({ id: 'ch2' }) })

    expect(hook.result.current.state).toMatchObject({ sent: false, choiceId: 'ch2' })
  })
})

describe('useChoiceCard shape', () => {
  it.each([
    ['a permission with options', {}, { canAnswerHere: true, terminalOnly: false, flat: true }],
    [
      'an unanswerable request',
      { answerable: false },
      { canAnswerHere: false, terminalOnly: true, flat: false },
    ],
    [
      'a request with nothing to pick',
      { options: [] },
      { canAnswerHere: false, terminalOnly: true, flat: false },
    ],
    ['a question', asked(COLOURS), { canAnswerHere: true, terminalOnly: false, flat: false }],
  ])('treats %s', (_, patch, expected) => {
    const hook = mount(patch)

    expect(hook.result.current).toMatchObject(expected)
  })

  it.each([
    ['a form it can draw', FORM, false],
    ['a form it cannot draw', '{"type":"array"}', true],
  ])('asks for the terminal when an elicitation has %s: %s', (_, schema, needsTerminal) => {
    const hook = mount({ kind: 'elicitation', options: [], schema })

    expect(hook.result.current.needsTerminal).toBe(needsTerminal)
  })

  it('offers only a decline control for an elicitation and reports the first field problem', () => {
    const hook = mount({ kind: 'elicitation', options: [], schema: FORM })

    expect(hook.result.current.controls.map((option) => option.id)).toEqual(['decline'])
    expect(hook.result.current.formError).toBe('Name is required')
  })
})

describe('useChoiceCard keys', () => {
  it.each([
    ['a digit picks the option in that place', '1', {}, 'd'],
    ['Enter takes the allow option', 'Enter', {}, 'a'],
  ])('on the card, %s', async (_, key, init, optionId) => {
    const hook = mount()

    press(hook, key, init)

    await vi.waitFor(() =>
      expect(answerChoice).toHaveBeenCalledWith('w1', 'c1', 'ch1', { optionIds: [optionId] }),
    )
  })

  it.each([
    ['a modified key', '1', { ctrlKey: true }],
    ['a held key', '1', { repeat: true }],
    ['a digit past the options', '5', {}],
    ['another key', 'x', {}],
  ])('ignores %s', (_, key, init) => {
    const hook = mount()

    press(hook, key, init)

    expect(answerChoice).not.toHaveBeenCalled()
  })

  it.each([
    ['inactive', false, {}],
    ['a card already sent', true, {}],
  ])('ignores keys on %s', async (_, active, patch) => {
    const hook = mount(patch, active)
    if (active) await act(() => hook.result.current.send(['a']))
    vi.mocked(answerChoice).mockClear()

    press(hook, '1')

    expect(answerChoice).not.toHaveBeenCalled()
  })

  it('answers from the page when nothing is focused, but never on Enter there', async () => {
    mount()

    pageKey('Enter')
    expect(answerChoice).not.toHaveBeenCalled()
    pageKey('2')

    await vi.waitFor(() =>
      expect(answerChoice).toHaveBeenCalledWith('w1', 'c1', 'ch1', { optionIds: ['a'] }),
    )
  })

  it('stops listening to the page when it unmounts', () => {
    const hook = mount()
    hook.unmount()

    pageKey('1')

    expect(answerChoice).not.toHaveBeenCalled()
  })
})

describe('useChoiceCard questions', () => {
  it('picks a single answer, replacing the previous one', () => {
    const hook = mount(asked(COLOURS))

    press(hook, '1')
    press(hook, '2')

    expect(hook.result.current.picks).toEqual(['blue'])
  })

  it('toggles answers of a multiple-choice question', () => {
    const hook = mount(asked(COLOURS, true))

    press(hook, '1')
    press(hook, '2')
    press(hook, '1')

    expect(hook.result.current.picks).toEqual(['blue'])
  })

  it('sends the picks on Enter once the only question is answered', async () => {
    const hook = mount(asked(COLOURS))

    press(hook, 'Enter')
    expect(answerChoice).not.toHaveBeenCalled()
    press(hook, '2')
    press(hook, 'Enter')

    await vi.waitFor(() =>
      expect(answerChoice).toHaveBeenCalledWith('w1', 'c1', 'ch1', { optionIds: ['blue'] }),
    )
  })

  it('moves to the next question on Enter and sends every pick on the last', async () => {
    const hook = mount({
      kind: 'form',
      options: [],
      questions: [
        { id: 'q1', title: 'One', text: 'One', multi: false, options: COLOURS },
        { id: 'q2', title: 'Two', text: 'Two', multi: false, options: COLOURS },
      ],
    })

    press(hook, '1')
    press(hook, 'Enter')
    expect(hook.result.current).toMatchObject({ step: 1, lastStep: true })
    press(hook, '2')
    press(hook, 'Enter')

    await vi.waitFor(() =>
      expect(answerChoice).toHaveBeenCalledWith('w1', 'c1', 'ch1', { optionIds: ['red', 'blue'] }),
    )
  })
})

describe('useChoiceCard forms', () => {
  const field = () => Object.assign(document.createElement('input'))

  it('declines on Escape', async () => {
    const hook = mount({ kind: 'elicitation', options: [], schema: FORM })
    const { event } = cardKey('Escape', {}, field())

    act(() => hook.result.current.onKeyDown(event))

    await vi.waitFor(() =>
      expect(answerChoice).toHaveBeenCalledWith('w1', 'c1', 'ch1', { optionIds: ['decline'] }),
    )
  })

  it('holds Enter in a field while the form has a problem', () => {
    const hook = mount({ kind: 'elicitation', options: [], schema: FORM })
    const { event, preventDefault } = cardKey('Enter', {}, field())

    act(() => hook.result.current.onKeyDown(event))

    expect(preventDefault).not.toHaveBeenCalled()
    expect(answerChoice).not.toHaveBeenCalled()
  })

  it('accepts with the form content on Enter in a field once the form is valid', async () => {
    const schema = JSON.stringify({
      type: 'object',
      properties: { name: { type: 'string', default: 'Ada' } },
    })
    const hook = mount({ kind: 'elicitation', options: [], schema })
    const { event } = cardKey('Enter', {}, field())

    act(() => hook.result.current.onKeyDown(event))

    await vi.waitFor(() =>
      expect(answerChoice).toHaveBeenCalledWith('w1', 'c1', 'ch1', {
        optionIds: ['accept'],
        content: { name: 'Ada' },
      }),
    )
  })
})

describe('a half-given answer', () => {
  const question = asked(COLOURS)

  it('is still there when the card comes back', () => {
    const first = mount(question)
    press(first, '2')
    first.unmount()

    expect(mount(question).result.current.picks).toEqual(['blue'])
  })

  it('keeps the typed form values and belongs to its own chat', () => {
    const form: Partial<AgentChoice> = { kind: 'elicitation', options: [], schema: FORM }
    const first = mount(form)
    act(() => first.result.current.update({ values: { name: 'half' } }))
    first.unmount()

    expect(mount(form).result.current.values).toEqual({ name: 'half' })
    expect(mount({ ...form, id: 'ch2' }).result.current.values).toEqual({ name: '' })
  })

  it('is dropped once it is sent', async () => {
    const first = mount(question)
    press(first, '2')
    await act(() => first.result.current.send(['blue']))
    first.unmount()

    expect(mount(question).result.current.picks).toEqual([])
  })

  it('stays when sending fails', async () => {
    vi.mocked(answerChoice).mockRejectedValue(new Error('down'))
    const first = mount(question)
    press(first, '2')
    await act(() => first.result.current.send(['blue']))
    first.unmount()

    expect(mount(question).result.current.picks).toEqual(['blue'])
  })
})
