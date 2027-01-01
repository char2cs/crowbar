import { events, request } from '@crowbar/pane-sdk'
import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { resolveIdentity, useCurrentIdentity } from '@/review/identity/use-current-identity'
import type { IdentityDto } from '@/review/identity/identity-dto'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn() } }))

const requestMock = vi.mocked(request)

function identity(login: string): IdentityDto {
  return { login, displayName: login, avatarUrl: `https://x/${login}.png` }
}

beforeEach(() => {
  requestMock.mockReset()
  vi.mocked(events.on).mockReset()
  vi.mocked(events.on).mockReturnValue(vi.fn())
})

describe('useCurrentIdentity', () => {
  const cases = [
    {
      name: 'is empty until git answers, then the identity',
      run: async () => {
        requestMock.mockResolvedValue(identity('octocat'))

        const { result } = renderHook(() => useCurrentIdentity('ws-ready'))
        expect(result.current).toEqual({ identity: null, failed: false })

        await waitFor(() => expect(result.current.identity).toEqual(identity('octocat')))
        expect(requestMock).toHaveBeenCalledWith('git.identity', { workspace: 'ws-ready' })
      },
    },
    {
      name: 'flags the failure when git cannot tell who the user is',
      run: async () => {
        requestMock.mockRejectedValue(new Error('no token'))

        const { result } = renderHook(() => useCurrentIdentity('ws-fail'))
        await act(async () => {})

        expect(result.current).toEqual({ identity: null, failed: true })
        expect(requestMock).toHaveBeenCalledTimes(1)
      },
    },
    {
      name: 'asks again when the computer is back',
      run: async () => {
        requestMock.mockRejectedValueOnce(new Error('offline'))
        const { result } = renderHook(() => useCurrentIdentity('ws-back'))
        await waitFor(() => expect(result.current.failed).toBe(true))

        requestMock.mockResolvedValue(identity('octocat'))
        act(() => vi.mocked(events.on).mock.calls.forEach(([, handler]) => handler(null)))

        await waitFor(() =>
          expect(result.current).toEqual({ identity: identity('octocat'), failed: false }),
        )
      },
    },
    {
      name: 'starts from the identity already known for the workspace',
      run: async () => {
        requestMock.mockResolvedValue(identity('mona'))
        await resolveIdentity('ws-known')

        const { result } = renderHook(() => useCurrentIdentity('ws-known'))

        expect(result.current.identity).toEqual(identity('mona'))
        expect(requestMock).toHaveBeenCalledTimes(1)
      },
    },
  ]

  it.each(cases)('$name', ({ run }) => run())
})

describe('resolveIdentity', () => {
  const cases = [
    {
      name: 'asks once for concurrent callers',
      run: async () => {
        requestMock.mockResolvedValue(identity('shared'))

        const [first, second] = await Promise.all([
          resolveIdentity('ws-shared'),
          resolveIdentity('ws-shared'),
        ])

        expect(first).toEqual(identity('shared'))
        expect(second).toEqual(identity('shared'))
        expect(requestMock).toHaveBeenCalledTimes(1)
      },
    },
    {
      name: 'asks again after a failure',
      run: async () => {
        requestMock.mockRejectedValueOnce(new Error('502'))
        await expect(resolveIdentity('ws-retry')).rejects.toThrow('502')

        requestMock.mockResolvedValueOnce(identity('back'))
        expect(await resolveIdentity('ws-retry')).toEqual(identity('back'))
      },
    },
  ]

  it.each(cases)('$name', ({ run }) => run())
})
