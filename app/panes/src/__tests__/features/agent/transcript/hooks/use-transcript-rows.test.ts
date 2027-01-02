import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { ledger, seedFeed } from '@/__tests__/__fixtures__/transcript/ledger-rows'
import { chatStore } from '@/features/agent/stores/chat-store'
import type { PromptMoment } from '@/features/agent/api/prompt/prompt-moment'
import type { SendingItem } from '@/features/agent/stores/item/work/sending-item'
import { setDevice } from '@/__tests__/__fixtures__/shell/set-device'
import { useTranscriptRows } from '@/features/agent/transcript/hooks/use-transcript-rows'
import { provider, setProviders, writeChat } from '@/__tests__/__fixtures__/chat/agent-chat'

const sending = (requestId: string): SendingItem => ({
  requestId,
  wsId: 'ws-1',
  text: `prompt ${requestId}`,
})

beforeEach(() =>
  chatStore.setState({ feeds: {}, sending: {}, refused: {}, unanswered: {}, expanded: {} }),
)

describe('useTranscriptRows', () => {
  it('lists the rows of the feed with the place of each', () => {
    const l = ledger()
    seedFeed('chat-1', [
      l.prompt('r1', 'look'),
      l.start('turn-1', 'r1'),
      l.text('turn-1', 'm1', 0, 'Done.', true),
      l.end('turn-1'),
    ])
    const { result } = renderHook(() => useTranscriptRows({ chatId: 'chat-1', working: false }))
    expect(result.current.rows).toHaveLength(2)
    const [user, reply] = result.current.rows
    expect(result.current.places.get(user!)).toEqual({ firstTurn: true })
    expect(result.current.places.get(reply!)).toEqual({ firstReply: true, turnbar: true })
    expect(result.current.itemOf(user!)?.kind).toBe('user')
    const nobody = renderHook(() => useTranscriptRows({ chatId: 'nobody', working: false }))
    expect(nobody.result.current.rows).toEqual([])
    expect(nobody.result.current.items).toBeUndefined()
  })

  it.each([
    { device: 'phone', isSetApart: false },
    { device: 'computer', isSetApart: true },
  ] as const)(
    'sets the first message apart on a $device: $isSetApart',
    ({ device, isSetApart }) => {
      setDevice(device)
      const l = ledger()
      seedFeed('chat-1', [l.prompt('r1', 'look'), l.start('turn-1', 'r1'), l.end('turn-1')])
      const { result } = renderHook(() => useTranscriptRows({ chatId: 'chat-1', working: false }))
      expect(result.current.places.get(result.current.rows[0]!)?.firstTurn).toBe(isSetApart)
      setDevice('computer')
    },
  )

  it('makes a row of each part of a long message', () => {
    const l = ledger()
    const text = 'A paragraph of some words.\n\n'.repeat(5000)
    seedFeed('chat-1', [
      l.prompt('r1', 'look'),
      l.start('turn-1', 'r1'),
      l.text('turn-1', 'm1', 0, text, true),
      l.end('turn-1'),
    ])
    const { result } = renderHook(() => useTranscriptRows({ chatId: 'chat-1', working: false }))
    const { rows, parts, places, itemOf } = result.current
    const [, ...ofMessage] = rows
    expect(ofMessage.length).toBeGreaterThan(5)
    expect(ofMessage.map((id) => parts.get(id)?.text).join('')).toBe(text)
    expect(ofMessage.map((id) => itemOf(id)?.kind)).toEqual(ofMessage.map(() => 'text'))
    const [first, last] = [ofMessage[0]!, ofMessage.at(-1)!]
    expect(places.get(first)).toEqual({ firstReply: true, turnbar: false })
    expect(places.get(last)).toEqual({ firstReply: true, turnbar: true })
  })

  it('appends a prompt on its way that the feed does not hold yet', () => {
    const l = ledger()
    seedFeed('chat-1', [l.prompt('r1', 'look'), l.start('turn-1', 'r1'), l.end('turn-1')])
    const { result } = renderHook(() => useTranscriptRows({ chatId: 'chat-1', working: false }))
    act(() => chatStore.setState({ sending: { 'chat-1': [sending('r2')] } }))
    expect(result.current.rows.at(-1)).toBe('p:r2')
    expect(result.current.itemOf('p:r2')).toMatchObject({ kind: 'user', text: 'prompt r2' })
  })

  it.each<{ name: string; moments: PromptMoment[]; tail: string[] }>([
    { name: 'shows a follow-up behind a POST', moments: ['turn'], tail: ['p:r2', 'p:r3'] },
    { name: 'leaves a follow-up to the tray', moments: [], tail: ['p:r1'] },
  ])('$name', ({ moments, tail }) => {
    writeChat({ id: 'chat-1', activeProviderId: 'agent' })
    setProviders([provider('agent', 'Agent', { promptAcceptsDuring: moments })])
    const l = ledger()
    seedFeed('chat-1', [l.prompt('r1', 'look'), l.start('turn-1', 'r1')])
    const { result } = renderHook(() => useTranscriptRows({ chatId: 'chat-1', working: true }))

    act(() => chatStore.setState({ sending: { 'chat-1': [sending('r2'), sending('r3')] } }))

    expect(result.current.rows.slice(-tail.length)).toEqual(tail)
  })
})
