import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '@/lib/errors/problem/api-error'
import { useSlashCatalog } from '@/features/agent/hooks/prompt-assist/use-slash-catalog'
import { useLocalOperationsStore } from '@/lib/store/local-operations'
import { putEntities, resetEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { pairRemoteHost, resetHostWorld } from '@/__tests__/__fixtures__/entities/remote-host'
import { threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'

const getSlashCatalog = vi.fn()

vi.mock('@/features/agent/api/chat/agent-chat-reads', () => ({
  getSlashCatalog: (...args: unknown[]) => getSlashCatalog(...args),
}))

const catalog = { providerId: 'claude', completeness: 'partial', items: [] }

type Props = { active: boolean; providerId?: string }

function mount(initialProps: Props) {
  return renderHook(
    ({ active, providerId = 'claude' }: Props) =>
      useSlashCatalog({ wsId: 'ws1', chatId: 'c1', providerId, active }),
    { initialProps },
  )
}

beforeEach(() => {
  getSlashCatalog.mockReset()
  getSlashCatalog.mockImplementation((_ws: string, _chat: string, _signal: AbortSignal) =>
    Promise.resolve(catalog),
  )
})

const sentCreate = {
  id: 'c1',
  kind: 'thread.create',
  label: 'New thread',
  spaceId: 'p1',
  threadId: 'c1',
  state: 'succeeded' as const,
  items: [],
  dismissed: false,
  createdAt: '2026-01-01T00:00:00Z',
  updatedAt: '2026-01-01T00:00:00Z',
  local: true as const,
}

const threadIs = (state: 'pending' | 'ready') =>
  putEntities('thread', [threadRecord({ thread: 'c1', spaceId: 'p1', state })])

describe('useSlashCatalog presaving', () => {
  it('asks nothing of a thread still being set up, and asks once it is ready', async () => {
    resetEntities()
    threadIs('pending')
    mount({ active: true })
    expect(getSlashCatalog).not.toHaveBeenCalled()

    act(() => threadIs('ready'))

    await waitFor(() => expect(getSlashCatalog).toHaveBeenCalledTimes(1))
    resetEntities()
  })

  it('asks nothing of a sent thread the stream has not listed yet', async () => {
    resetEntities()
    useLocalOperationsStore.setState({ ops: { c1: sentCreate } })
    mount({ active: true })
    expect(getSlashCatalog).not.toHaveBeenCalled()

    act(() => threadIs('ready'))

    await waitFor(() => expect(getSlashCatalog).toHaveBeenCalledTimes(1))
    useLocalOperationsStore.setState({ ops: {} })
    resetEntities()
  })

  it('probes nothing while the chat is not active', () => {
    mount({ active: false })

    expect(getSlashCatalog).not.toHaveBeenCalled()
  })

  it.each([
    ['probes once when first shown and keeps the catalogue across hide and show', null, 'ready'],
    [
      'does not re-ask a provider the daemon declared has no catalogue',
      new ApiError('unavailable', 422),
      'error',
    ],
  ])('%s', async (_name, refusal, settled) => {
    if (refusal) getSlashCatalog.mockRejectedValue(refusal)
    const { result, rerender } = mount({ active: true })
    await waitFor(() => expect(result.current.state.state).toBe(settled))

    rerender({ active: false })
    rerender({ active: true })
    await act(async () => {})

    expect(getSlashCatalog).toHaveBeenCalledTimes(1)
    expect(result.current.state.state).toBe(settled)
  })

  it('asks again after a provider switch, since those are another CLI skills', async () => {
    const { result, rerender } = mount({ active: true })
    await waitFor(() => expect(result.current.state.state).toBe('ready'))
    getSlashCatalog.mockResolvedValue({ ...catalog, providerId: 'codex' })

    rerender({ active: true, providerId: 'codex' })

    await waitFor(() => expect(getSlashCatalog).toHaveBeenCalledTimes(2))
  })

  it('returns closed and asks again when the scope comes back after a switch', async () => {
    const { result, rerender } = mount({ active: true })
    await waitFor(() => expect(result.current.state.state).toBe('ready'))
    act(() => result.current.noteQuery(''))
    expect(result.current.open).toBe(true)
    getSlashCatalog.mockResolvedValue({ ...catalog, providerId: 'codex' })

    rerender({ active: true, providerId: 'codex' })
    getSlashCatalog.mockResolvedValue(catalog)
    rerender({ active: true, providerId: 'claude' })

    expect(result.current.open).toBe(false)
    expect(result.current.state.state).toBe('closed')
    await waitFor(() => expect(result.current.state.state).toBe('ready'))
    expect(getSlashCatalog).toHaveBeenCalledTimes(3)
  })

  it('retries a failed probe the next time the chat is shown', async () => {
    getSlashCatalog.mockRejectedValueOnce(new Error('probe failed'))
    const { result, rerender } = mount({ active: true })
    await waitFor(() => expect(result.current.state.state).toBe('error'))

    rerender({ active: false })
    rerender({ active: true })

    await waitFor(() => expect(result.current.state.state).toBe('ready'))
    expect(getSlashCatalog).toHaveBeenCalledTimes(2)
  })
})

describe('useSlashCatalog on another host', () => {
  it('mounts for a thread whose host has listed nothing yet', async () => {
    resetHostWorld()
    pairRemoteHost('host-1')
    const { result } = mount({ active: true })

    await waitFor(() => expect(result.current.state.state).toBe('ready'))
    resetHostWorld()
  })
})

describe('useSlashCatalog filtering', () => {
  const item = (name: string, description = '') => ({
    id: name,
    kind: 'builtin',
    label: `/${name}`,
    description,
    insertText: `/${name} `,
    source: '',
  })

  it('ranks the commands whose name starts with the query above a description match', async () => {
    getSlashCatalog.mockResolvedValue({
      ...catalog,
      items: [item('clear', 'Start over'), item('resume', 'Pick a conversation'), item('config')],
    })
    const { result } = mount({ active: true })
    await waitFor(() => expect(result.current.state.state).toBe('ready'))

    act(() => result.current.noteQuery('con'))

    expect(result.current.items.map((i) => i.label)).toEqual(['/config', '/resume'])
  })

  it('clamps the highlight to a shrunken list and restores the chosen item when it grows again', async () => {
    getSlashCatalog.mockResolvedValue({
      ...catalog,
      items: [item('clear', 'Start over'), item('resume', 'Pick a conversation'), item('config')],
    })
    const { result } = mount({ active: true })
    await waitFor(() => expect(result.current.state.state).toBe('ready'))
    act(() => result.current.noteQuery(''))
    act(() => result.current.move(-1))
    expect(result.current.selected).toBe(2)

    act(() => result.current.noteQuery('con'))
    expect(result.current.selected).toBe(1)

    act(() => result.current.noteQuery(''))
    expect(result.current.selected).toBe(2)
  })
})
