import { beforeEach, describe, expect, it, vi } from 'vitest'
import { loadChoices } from '@/features/agent/composer/new-thread-footer/feed/load-choices'

const fetched = vi.hoisted(() => ({ apiFetch: vi.fn() }))
vi.mock('@/lib/api/fetch', () => ({ apiFetch: fetched.apiFetch }))
vi.mock('@/lib/host/host-resolve', () => ({ hostIdForProject: () => 'local' }))

const source = { extensionId: 'git', action: 'git.remote-branches', spaceId: 's1', folderId: 'f1' }

beforeEach(() => fetched.apiFetch.mockReset())

describe('loadChoices', () => {
  it('asks the extension action for the field as a page and reads its choices', async () => {
    fetched.apiFetch.mockResolvedValue({
      value: JSON.stringify([
        { value: 'a', label: 'A', icon: 'git-branch' },
        { value: 'b', label: 'B', enabled: false },
      ]),
    })

    const choices = await loadChoices(source)

    const [path, init] = fetched.apiFetch.mock.calls[0] as [string, RequestInit]
    expect(path).toBe('/v1/ext/git/action')
    expect(JSON.parse(init.body as string)).toEqual({
      id: 'git.remote-branches',
      origin: 'page',
      spaceId: 's1',
      folderId: 'f1',
    })
    expect(choices).toEqual([
      { value: 'a', label: 'A', enabled: true, icon: 'git-branch' },
      { value: 'b', label: 'B', enabled: false },
    ])
  })

  it.each([
    ['a list that is not a list', '{"value":"a"}', []],
    [
      'items that are not choices',
      '[1, null, {"value": 2, "label": "x"}, {"value":"ok","label":"Ok"}]',
      [{ value: 'ok', label: 'Ok', enabled: true }],
    ],
  ])('keeps only what reads as choices: %s', async (_name, value, expected) => {
    fetched.apiFetch.mockResolvedValue({ value })
    expect(await loadChoices(source)).toEqual(expected)
  })
})
