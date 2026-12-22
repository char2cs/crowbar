import { request } from '@crowbar/pane-sdk'
import { expect, it, vi } from 'vitest'
import { getIdentity } from '@/review/identity/identity-api'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn() } }))

it('getIdentity asks git.identity for the workspace', async () => {
  const dto = { login: 'octocat', displayName: 'The Octocat', avatarUrl: 'https://x/a.png' }
  vi.mocked(request).mockResolvedValueOnce(dto)

  const result = await getIdentity('w1')

  expect(request).toHaveBeenCalledWith('git.identity', { workspace: 'w1' })
  expect(result).toEqual(dto)
})
