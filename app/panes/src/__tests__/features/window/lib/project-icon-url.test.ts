import { describe, expect, it, vi } from 'vitest'
import { isImageUrl, projectIconUrl } from '@/features/window/lib/project-icon-url'

const resolved = vi.hoisted(() => ({ value: true }))

vi.mock('@/lib/host/host-resolve', () => ({ isHostResolved: () => resolved.value }))
vi.mock('@/lib/project/project-url', () => ({
  projectAssetURL: (id: string, path: string) => `asset://${id}/${path}`,
}))

describe('isImageUrl', () => {
  it.each([
    [undefined, false],
    ['', false],
    ['emoji:🚀', false],
    ['asset://p/a.png', true],
  ])('classifies %s', (url, expected) => {
    expect(isImageUrl(url)).toBe(expected)
  })
})

describe('projectIconUrl', () => {
  it.each([
    [true, 'a.png', 'asset://p1/a.png'],
    [true, undefined, undefined],
    [false, 'a.png', undefined],
  ])('host resolved %s, avatar %s', (isResolved, avatarUrl, expected) => {
    resolved.value = isResolved
    expect(projectIconUrl({ id: 'p1', avatarUrl })).toBe(expected)
  })
})
