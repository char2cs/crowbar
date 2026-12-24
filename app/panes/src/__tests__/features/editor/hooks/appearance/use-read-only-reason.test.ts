import { act, renderHook } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { bufferSession } from '@/entries/buffer/buffer-session'
import { useReadOnlyReason } from '@/features/editor/hooks/appearance/use-read-only-reason'
import { folderRecord, threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import {
  projectDTO,
  putEntities,
  resetEntities,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'

const REASON = 'Read-only: this branch is locked'

function lock(denied: boolean): void {
  putEntities('folder', [
    folderRecord({
      id: 'w',
      owner: 'git',
      path: '/w',
      writeDeny: { denied, reason: denied ? REASON : undefined },
    }),
  ])
}

beforeEach(() => {
  resetEntities()
  putEntities('space', [projectDTO({ id: 's1', root: '/space' })])
  putEntities('thread', [threadRecord({ thread: 't', folderId: 'w' })])
})

afterEach(() => bufferSession.setState({ readOnlyReason: null }))

describe('useReadOnlyReason', () => {
  it('is null while nothing names a reason and follows the one the shell passes', () => {
    const { result } = renderHook(() => useReadOnlyReason('t'))
    expect(result.current).toBeNull()

    act(() => bufferSession.setState({ readOnlyReason: REASON }))
    expect(result.current).toBe(REASON)

    act(() => bufferSession.setState({ readOnlyReason: null }))
    expect(result.current).toBeNull()
  })

  it('gives the reason of the chat’s locked branch without a shell', () => {
    lock(false)
    const { result } = renderHook(() => useReadOnlyReason('t'))
    expect(result.current).toBeNull()

    act(() => lock(true))
    expect(result.current).toBe(REASON)

    act(() => lock(false))
    expect(result.current).toBeNull()
  })

  it('is null for a buffer with no chat', () => {
    lock(true)
    const { result } = renderHook(() => useReadOnlyReason(undefined))
    expect(result.current).toBeNull()
  })
})
