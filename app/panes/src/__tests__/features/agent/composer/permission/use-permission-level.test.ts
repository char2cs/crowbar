import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
<<<<<<< HEAD:app/panes/src/__tests__/features/agent/composer/use-permission-level.test.ts
import type { PermissionLevel } from '@/features/agent/api/provider/permission-level'
import type { PermissionTarget } from '@/features/agent/composer/permission/permission-target'
import { usePermissionLevel } from '@/features/agent/composer/permission/use-permission-level'
import { toast } from '@/features/window/stores/notice/toast-store'
=======
import type { PermissionLevel } from '@/features/agent/api/provider/permission-level'
import type { PermissionTarget } from '@/features/agent/composer/permission/permission-target'
import { usePermissionLevel } from '@/features/agent/composer/permission/use-permission-level'
import { toast } from '@/features/window/stores/notice/toast-store'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/features/agent/composer/permission/use-permission-level.test.ts
import { resetChatStore, writeChat } from '@/__tests__/__fixtures__/agent-chat'
import { resetHostWorld } from '@/__tests__/__fixtures__/remote-host'

const { setLevelFn, defaultLevelFn } = vi.hoisted(() => ({
  setLevelFn: vi.fn(),
  defaultLevelFn: vi.fn(),
}))

vi.mock('@/features/agent/api/chat/agent-chat-commands', () => ({
  setChatPermissionLevel: (...args: unknown[]) => setLevelFn(...args),
}))
vi.mock('@/features/agent/api/provider/agent-providers-api', () => ({
  PERMISSION_LEVEL_OPTIONS: [
    { value: 'guarded', label: 'Guarded' },
    { value: 'trusted', label: 'Trusted' },
    { value: 'full-auto', label: 'Full Auto' },
  ],
  getDefaultPermissionLevel: (...args: unknown[]) => defaultLevelFn(...args),
}))

const ALL: PermissionLevel[] = ['guarded', 'trusted', 'full-auto']

const mount = (target: PermissionTarget | null) => renderHook(() => usePermissionLevel(target))
const chat = (levels: PermissionLevel[] = ALL): PermissionTarget => ({
  wsId: 'w1',
  chatId: 'c1',
  levels,
})

beforeEach(() => {
  resetHostWorld()
  resetChatStore()
  setLevelFn.mockReset()
  setLevelFn.mockResolvedValue(undefined)
  defaultLevelFn.mockReset()
  defaultLevelFn.mockResolvedValue('guarded')
})

describe('usePermissionLevel', () => {
  it('has nothing to offer without a target', () => {
    const hook = mount(null)

    expect(hook.result.current).toMatchObject({ options: [], level: '' })
    expect(defaultLevelFn).not.toHaveBeenCalled()
  })

  it.each([
    [ALL, ['guarded', 'trusted', 'full-auto']],
    [['trusted'] as PermissionLevel[], ['trusted']],
    [undefined, []],
  ])('offers the levels %j as %j', (levels, expected) => {
    const hook = mount({ wsId: 'w1', chatId: 'c1', levels })

    expect(hook.result.current.options.map((option) => option.value)).toEqual(expected)
  })

  it('reads the level the chat is pinned to without asking the host', () => {
    writeChat({ id: 'c1', permissionLevel: 'trusted' })

    const hook = mount(chat())

    expect(hook.result.current.level).toBe('trusted')
    expect(defaultLevelFn).not.toHaveBeenCalled()
  })

  it.each([
    ['the host default', 'trusted', ALL, 'trusted'],
    [
      'the nearest more permissive level the provider offers',
      'guarded',
      ['trusted', 'full-auto'] as PermissionLevel[],
      'trusted',
    ],
    [
      'the last offered level when none is as permissive',
      'full-auto',
      ['guarded', 'trusted'] as PermissionLevel[],
      'trusted',
    ],
  ])('inherits %s', async (_, hostDefault, levels, expected) => {
    defaultLevelFn.mockResolvedValue(hostDefault)

    const hook = mount(chat(levels))

    await waitFor(() => expect(hook.result.current.level).toBe(expected))
  })

  it('stays empty when the host default cannot be read', async () => {
    defaultLevelFn.mockRejectedValue(new Error('down'))

    const hook = mount(chat())

    await waitFor(() => expect(defaultLevelFn).toHaveBeenCalled())
    expect(hook.result.current.level).toBe('')
  })

  it('shows a picked level at once and writes it to the chat', async () => {
    const hook = mount(chat())

    act(() => hook.result.current.setLevel('full-auto'))

    expect(hook.result.current.level).toBe('full-auto')
    expect(setLevelFn).toHaveBeenCalledWith('w1', 'c1', 'full-auto')
  })

  it.each([[''], [null]] as const)('ignores a pick of %j', (value) => {
    const hook = mount(chat())

    act(() => hook.result.current.setLevel(value))

    expect(setLevelFn).not.toHaveBeenCalled()
  })

  it('takes the pick back and says so when the write fails', async () => {
    const error = vi.spyOn(toast, 'error').mockImplementation(() => '')
    setLevelFn.mockRejectedValue(new Error('down'))
    writeChat({ id: 'c1', permissionLevel: 'guarded' })
    const hook = mount(chat())

    act(() => hook.result.current.setLevel('full-auto'))

    await waitFor(() => expect(hook.result.current.level).toBe('guarded'))
    expect(error).toHaveBeenCalledWith(
      'Could not set permission level',
      'Crowbar could not reach the daemon — try again.',
    )
  })

  it('hands a pick on a new chat’s draft to the draft instead of the daemon', () => {
    const onPick = vi.fn()
    const hook = mount({ ...chat(), draft: { hostId: 'local', level: 'trusted', onPick } })

    expect(hook.result.current.level).toBe('trusted')
    act(() => hook.result.current.setLevel('full-auto'))

    expect(onPick).toHaveBeenCalledWith('full-auto')
    expect(setLevelFn).not.toHaveBeenCalled()
  })

  it('inherits the draft host’s default while the draft has no level', async () => {
    defaultLevelFn.mockResolvedValue('trusted')

    const hook = mount({ ...chat(), draft: { hostId: 'h9', level: '', onPick: vi.fn() } })

    await waitFor(() => expect(hook.result.current.level).toBe('trusted'))
    expect(defaultLevelFn).toHaveBeenCalledWith('h9')
  })
})
