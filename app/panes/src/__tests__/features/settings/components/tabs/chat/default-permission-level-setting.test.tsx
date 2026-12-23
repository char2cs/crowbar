import { act, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'

const { getDefaultPermissionLevelFn, updateDefaultPermissionLevelFn, toastErrorFn } = vi.hoisted(
  () => ({
    getDefaultPermissionLevelFn: vi.fn(),
    updateDefaultPermissionLevelFn: vi.fn(),
    toastErrorFn: vi.fn(),
  }),
)

vi.mock('@/features/agent/api/provider/agent-providers-api', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/features/agent/api/provider/agent-providers-api')>()),
  getDefaultPermissionLevel: (...a: unknown[]) => getDefaultPermissionLevelFn(...a),
  updateDefaultPermissionLevel: (...a: unknown[]) => updateDefaultPermissionLevelFn(...a),
}))

vi.mock('@/features/window/stores/notice/toast-store', () => ({
  toast: { error: (...a: unknown[]) => toastErrorFn(...a) },
}))

if (typeof window.PointerEvent !== 'function') {
  vi.stubGlobal('PointerEvent', class PointerEventShim extends MouseEvent {})
}

import { DefaultPermissionLevelSetting } from '@/features/settings/components/tabs/chat/default-permission-level-setting'
import { deferred } from '@/__tests__/__fixtures__/deferred'

beforeEach(() => {
  getDefaultPermissionLevelFn.mockReset().mockResolvedValue('guarded')
  updateDefaultPermissionLevelFn.mockReset()
  toastErrorFn.mockReset()
})

const trigger = () => screen.getByTestId('default-permission-level-trigger')

async function selectPermissionLevelOption(
  user: ReturnType<typeof userEvent.setup>,
  value: string,
) {
  await user.click(trigger())
  const option = await screen.findByTestId(`default-permission-level-option-${value}`)
  await waitFor(() => expect(getComputedStyle(option).pointerEvents).not.toBe('none'))
  await user.click(option)
}

describe('DefaultPermissionLevelSetting', () => {
  it('shows the level the daemon reports', async () => {
    getDefaultPermissionLevelFn.mockResolvedValue('trusted')
    render(<DefaultPermissionLevelSetting />)

    await waitFor(() => expect(trigger()).toHaveTextContent(/trusted/i))
  })

  it('offers Guarded, Trusted and Full Auto', async () => {
    const user = userEvent.setup()
    render(<DefaultPermissionLevelSetting />)

    await user.click(trigger())

    const options = screen
      .getAllByTestId(/^default-permission-level-option-/)
      .map((el) => el.textContent)
    expect(options).toEqual(['Guarded', 'Trusted', 'Full Auto'])
  })

  it('reflects whatever the backend returned on mount', async () => {
    getDefaultPermissionLevelFn.mockResolvedValue('trusted')

    render(<DefaultPermissionLevelSetting />)

    await waitFor(() => expect(trigger()).toHaveTextContent('Trusted'))
  })

  it('selecting Guarded PUTs it and updates the trigger', async () => {
    getDefaultPermissionLevelFn.mockResolvedValue('full-auto')
    updateDefaultPermissionLevelFn.mockResolvedValue('guarded')
    const user = userEvent.setup()

    render(<DefaultPermissionLevelSetting />)
    await waitFor(() => expect(trigger()).toHaveTextContent('Full Auto'))

    await selectPermissionLevelOption(user, 'guarded')

    expect(updateDefaultPermissionLevelFn).toHaveBeenCalledWith('guarded')
    await waitFor(() => expect(trigger()).toHaveTextContent('Guarded'))
  })

  it('rolls back and toasts when the write fails', async () => {
    updateDefaultPermissionLevelFn.mockRejectedValue(new Error('daemon is down'))
    const user = userEvent.setup()

    render(<DefaultPermissionLevelSetting />)
    await waitFor(() => expect(trigger()).toHaveTextContent('Guarded'))

    await selectPermissionLevelOption(user, 'trusted')

    await waitFor(() => expect(toastErrorFn).toHaveBeenCalled())
    expect(trigger()).toHaveTextContent('Guarded')
  })

  it('keeps the later selection when an earlier, now-stale write rejects after a later one resolves', async () => {
    const first = deferred<string>()
    const second = deferred<string>()
    updateDefaultPermissionLevelFn
      .mockReturnValueOnce(first.promise)
      .mockReturnValueOnce(second.promise)
    const user = userEvent.setup()

    render(<DefaultPermissionLevelSetting />)
    await waitFor(() => expect(trigger()).toHaveTextContent('Guarded'))

    await selectPermissionLevelOption(user, 'trusted')
    await selectPermissionLevelOption(user, 'full-auto')

    await act(async () => {
      second.resolve('full-auto')
    })
    await act(async () => {
      first.reject(new Error('daemon is down'))
    })

    expect(trigger()).toHaveTextContent('Full Auto')
    expect(toastErrorFn).not.toHaveBeenCalled()
  })
})
