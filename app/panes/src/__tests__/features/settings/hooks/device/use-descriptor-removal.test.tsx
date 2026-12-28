import { act, renderHook, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { ReactNode } from 'react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/features/agent/api/provider/agent-providers-api', () => ({
  removeDescriptor: vi.fn(),
  listGlobalProviders: vi.fn(),
}))

import '@/components/ui/dialog-host/dialog-host'
import { PrimitiveDialogProvider } from '@/components/ui/dialog-host/primitive-dialog-provider'
import {
  listGlobalProviders,
  removeDescriptor,
} from '@/features/agent/api/provider/agent-providers-api'
import { useDescriptorRemoval } from '@/features/settings/hooks/device/use-descriptor-removal'
import { useAgentProvidersStore } from '@/features/settings/stores/agent-providers-store'
import { ApiError } from '@/lib/errors/problem/api-error'
import { toastManager } from '@/lib/interaction/toast-manager'

const onRemoved = vi.fn()

function askToRemove() {
  const { result } = renderHook(() => useDescriptorRemoval({ onRemoved }), {
    wrapper: ({ children }: { children: ReactNode }) => (
      <PrimitiveDialogProvider>{children}</PrimitiveDialogProvider>
    ),
  })
  let removal!: Promise<void>
  act(() => {
    removal = result.current.remove({ id: 'mine', name: 'My Agent' })
  })
  const answer = async (name: string) => {
    await userEvent.click(await screen.findByRole('button', { name }))
    await act(() => removal)
  }
  return { result, answer }
}

beforeEach(() => {
  onRemoved.mockReset()
  vi.mocked(removeDescriptor).mockReset().mockResolvedValue(undefined)
  vi.mocked(listGlobalProviders).mockReset().mockResolvedValue([])
  useAgentProvidersStore.setState({ providers: [], status: 'idle' })
})

describe('useDescriptorRemoval', () => {
  it('asks first, saying what is deleted and what stays', async () => {
    askToRemove()

    const dialog = await screen.findByRole('dialog')

    expect(dialog).toHaveTextContent('Remove My Agent?')
    expect(dialog).toHaveTextContent(
      "Its descriptor is deleted from this computer. The CLI itself stays installed. Chats that used it stay readable, but can't continue.",
    )
    expect(removeDescriptor).not.toHaveBeenCalled()
  })

  it('removes, rechecks and reloads the providers once confirmed', async () => {
    const { answer } = askToRemove()

    await answer('Remove')

    expect(removeDescriptor).toHaveBeenCalledExactlyOnceWith('mine', undefined)
    expect(onRemoved).toHaveBeenCalledOnce()
    await waitFor(() => expect(useAgentProvidersStore.getState().status).toBe('ready'))
  })

  it('does nothing when cancelled', async () => {
    const { answer } = askToRemove()

    await answer('Cancel')

    expect(removeDescriptor).not.toHaveBeenCalled()
    expect(onRemoved).not.toHaveBeenCalled()
  })

  it('shows the daemon’s sentence when it refuses', async () => {
    const sentence = 'This agent has running chats. Stop them, then remove it.'
    vi.mocked(removeDescriptor).mockRejectedValue(new ApiError(sentence, 409, 'conflict'))
    const add = vi.spyOn(toastManager, 'add')
    const { result, answer } = askToRemove()

    await answer('Remove')

    expect(add).toHaveBeenCalledWith(
      expect.objectContaining({ title: 'Could not remove agent', description: sentence }),
    )
    expect(result.current.refusal).toBe(sentence)
    expect(onRemoved).not.toHaveBeenCalled()
    add.mockRestore()
  })
})
