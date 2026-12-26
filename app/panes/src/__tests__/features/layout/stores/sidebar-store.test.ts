import { afterEach, describe, expect, it } from 'vitest'
import { useSidebarStore } from '@/features/layout/stores/sidebar-store'

afterEach(() => {
  useSidebarStore.setState({ activePath: undefined })
})

describe('sidebar store', () => {
  it.each([
    ['starts with no active path', [], undefined],
    ['records the path the sidebar points at', ['/a/b.ts'], '/a/b.ts'],
    ['keeps only the latest path', ['/a/b.ts', '/c.ts'], '/c.ts'],
  ])('%s', (_name, updates, expected) => {
    updates.forEach((path) => useSidebarStore.getState().updateActivePath(path))

    expect(useSidebarStore.getState().activePath).toBe(expected)
  })
})
