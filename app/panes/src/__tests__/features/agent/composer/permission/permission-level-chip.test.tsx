import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { PermissionLevel } from '@/features/agent/api/provider/permission-level'
import { PermissionLevelChip } from '@/features/agent/composer/permission/permission-level-chip'
import { destroyHostRuntime } from '@/features/hosts/stores/host-runtime-registry'
import { toast } from '@/features/window/stores/notice/toast-store'
import { proxyMarkerError } from '@/lib/api/errors'
import { pairRemoteHost, resetHostWorld } from '@/__tests__/__fixtures__/entities/remote-host'
import { resetChatStore, writeChat } from '@/__tests__/__fixtures__/chat/agent-chat'

const { setChatPermissionLevelFn, defaultLevelFn } = vi.hoisted(() => ({
  setChatPermissionLevelFn: vi.fn(),
  defaultLevelFn: vi.fn(),
}))

vi.mock('@/features/agent/api/chat/agent-chat-commands', () => ({
  setChatPermissionLevel: (...args: unknown[]) => setChatPermissionLevelFn(...args),
}))
vi.mock('@/features/agent/api/provider/agent-providers-api', () => ({
  PERMISSION_LEVEL_OPTIONS: [
    { value: 'guarded', label: 'Guarded' },
    { value: 'trusted', label: 'Trusted' },
    { value: 'full-auto', label: 'Full Auto' },
  ],
  getDefaultPermissionLevel: (...args: unknown[]) => defaultLevelFn(...args),
}))

beforeEach(() => {
  resetChatStore()
  setChatPermissionLevelFn.mockReset()
  setChatPermissionLevelFn.mockResolvedValue(undefined)
  defaultLevelFn.mockReset()
  defaultLevelFn.mockResolvedValue('guarded')
})

const ALL: PermissionLevel[] = ['guarded', 'trusted', 'full-auto']

const NAMING_CASES: [string, PermissionLevel | undefined, PermissionLevel, PermissionLevel[]][] = [
  ['the level the chat is pinned to', 'trusted', 'guarded', ALL],
  ['the default level of the chat’s host while the chat inherits it', undefined, 'trusted', ALL],
  [
    'the nearest more permissive level when the provider lacks the default',
    undefined,
    'guarded',
    ['trusted', 'full-auto'],
  ],
]

describe('PermissionLevelChip', () => {
  function drawChip(chatId = 'c1', levels: PermissionLevel[] = ALL) {
    return render(<PermissionLevelChip target={{ wsId: 'w1', chatId, levels }} />)
  }

  const chipLabel = () => screen.getByTestId('chat-permission-level-chip')

  it.each(NAMING_CASES)('names %s on the footer chip', async (_, pinned, hostDefault, levels) => {
    writeChat({ id: 'c1', permissionLevel: pinned })
    defaultLevelFn.mockResolvedValue(hostDefault)
    drawChip('c1', levels)
    await waitFor(() => expect(chipLabel()).toHaveTextContent(/^Trusted$/))
  })

  it('names the remote host a pick could not reach, instead of blaming the daemon', async () => {
    pairRemoteHost('h1', 'Studio Mac')
    const toastError = vi.spyOn(toast, 'error').mockImplementation(() => '')
    setChatPermissionLevelFn.mockRejectedValue(proxyMarkerError('host-unreachable', 'h1'))
    const user = userEvent.setup()
    drawChip()

    await user.click(screen.getByTestId('chat-permission-level-chip'))
    await user.click(await screen.findByRole('menuitemradio', { name: /^Trusted/ }))

    await waitFor(() =>
      expect(toastError).toHaveBeenCalledExactlyOnceWith(
        'Couldn’t reach Studio Mac',
        'Check that it is online in Settings → Hosts.',
      ),
    )
    toastError.mockRestore()
    destroyHostRuntime('h1')
    resetHostWorld()
  })

  it('draws nothing when the provider declares no levels', () => {
    drawChip('c1', [])
    expect(screen.queryByTestId('chat-permission-level-chip')).toBeNull()
  })

  it('opens as a menu of only the declared levels and PUTs the pick', async () => {
    const user = userEvent.setup()
    drawChip('c1', ['trusted', 'full-auto'])

    await user.click(screen.getByTestId('chat-permission-level-chip'))
    expect(screen.queryByRole('menuitemradio', { name: /^Guarded/ })).toBeNull()
    expect(screen.queryByText('Applies to this chat')).toBeNull()
    await user.click(await screen.findByRole('menuitemradio', { name: /^Full Auto/ }))

    expect(setChatPermissionLevelFn).toHaveBeenCalledWith('w1', 'c1', 'full-auto')
    await waitFor(() =>
      expect(screen.getByTestId('chat-permission-level-chip')).toHaveTextContent(/^Full Auto$/),
    )
  })
})
