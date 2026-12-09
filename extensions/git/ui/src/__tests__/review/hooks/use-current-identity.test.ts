import { request } from '@crowbar/pane-sdk'
import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { resolveIdentity, useCurrentIdentity } from '@/review/hooks/use-current-identity'
import type { IdentityDto } from '@/review/types/identity-dto'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn() } }))

const requestMock = vi.mocked(request)

function identity(login: string): IdentityDto {
  return { login, displayName: login, avatarUrl: `https://x/${login}.png` }
}

beforeEach(() => {
  requestMock.mockReset()
})

describe('useCurrentIdentity', () => {
  it('is empty until git answers, then the identity', async () => {
    requestMock.mockResolvedValue(identity('octocat'))

    const { result } = renderHook(() => useCurrentIdentity('ws-ready'))
    expect(result.current).toEqual({ identity: null, failed: false })

    await waitFor(() => expect(result.current.identity).toEqual(identity('octocat')))
    expect(requestMock).toHaveBeenCalledWith('git.identity', { workspace: 'ws-ready' })
  })

  it('flags the failure when git cannot tell who the user is', async () => {
    requestMock.mockRejectedValue(new Error('no token'))

    const { result } = renderHook(() => useCurrentIdentity('ws-fail'))
    await act(async () => {})

    expect(result.current).toEqual({ identity: null, failed: true })
    expect(requestMock).toHaveBeenCalledTimes(1)
  })

  it('starts from the identity already known for the workspace', async () => {
    requestMock.mockResolvedValue(identity('mona'))
    await resolveIdentity('ws-known')

    const { result } = renderHook(() => useCurrentIdentity('ws-known'))

    expect(result.current.identity).toEqual(identity('mona'))
    expect(requestMock).toHaveBeenCalledTimes(1)
  })
})

describe('resolveIdentity', () => {
  it('asks once for concurrent callers', async () => {
    requestMock.mockResolvedValue(identity('shared'))

    const [first, second] = await Promise.all([
      resolveIdentity('ws-shared'),
      resolveIdentity('ws-shared'),
    ])

    expect(first).toEqual(identity('shared'))
    expect(second).toEqual(identity('shared'))
    expect(requestMock).toHaveBeenCalledTimes(1)
  })

  it('asks again after a failure', async () => {
    requestMock.mockRejectedValueOnce(new Error('502'))
    await expect(resolveIdentity('ws-retry')).rejects.toThrow('502')

    requestMock.mockResolvedValueOnce(identity('back'))
    expect(await resolveIdentity('ws-retry')).toEqual(identity('back'))
  })
})
