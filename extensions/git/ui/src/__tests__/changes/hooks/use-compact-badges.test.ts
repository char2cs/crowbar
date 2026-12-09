import { act, renderHook } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { useCompactBadges } from '@/changes/hooks/use-compact-badges'

type Listener = (values: Record<string, unknown>) => void

interface Heard {
  push: Listener
}

function remember(heard: Heard, listener: Listener): () => void {
  heard.push = listener
  return () => {}
}

describe('useCompactBadges', () => {
  it.each([
    [{ 'git.compactGitStatusBadges': true }, true],
    [{ 'git.compactGitStatusBadges': false }, false],
    [{}, false],
    [{ 'git.compactGitStatusBadges': 'yes' }, false],
  ])('reads %j as %s', (values, expected) => {
    const heard: Heard = { push: () => {} }
    const client = { onSettings: (listener: Listener) => remember(heard, listener) }
    const { result } = renderHook(() => useCompactBadges(client))
    expect(result.current).toBe(false)

    act(() => heard.push(values))
    expect(result.current).toBe(expected)
  })
})
