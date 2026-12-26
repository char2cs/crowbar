import { renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useChatProviders } from '@/features/agent/hooks/chat/use-chat-providers'
import { useAgentProvidersStore } from '@/features/settings/stores/agent-providers-store'

describe('useChatProviders', () => {
  const load = vi.fn()

  beforeEach(() => {
    load.mockReset()
    useAgentProvidersStore.setState({ status: 'idle', load })
  })

  it('loads the providers once while none have been asked for', () => {
    renderHook(() => useChatProviders('w1'))
    expect(load).toHaveBeenCalledExactlyOnceWith('w1')
  })

  it.each(['loading', 'ready', 'failed'] as const)('leaves a %s list alone', (status) => {
    useAgentProvidersStore.setState({ status })
    renderHook(() => useChatProviders('w1'))
    expect(load).not.toHaveBeenCalled()
  })
})
