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

function setDeny(writeDeny: { denied: boolean; reason?: string }): void {
  putEntities('folder', [folderRecord({ id: 'w', owner: 'git', path: '/w', writeDeny })])
}

const lockFolder = () => setDeny({ denied: true, reason: REASON })
const unlockFolder = () => setDeny({ denied: false })
const passReason = () => bufferSession.setState({ readOnlyReason: REASON })
const dropReason = () => bufferSession.setState({ readOnlyReason: null })

beforeEach(() => {
  resetEntities()
  putEntities('space', [projectDTO({ id: 's1', root: '/space' })])
  putEntities('thread', [threadRecord({ thread: 't', folderId: 'w' })])
})

afterEach(() => bufferSession.setState({ readOnlyReason: null }))

describe('useReadOnlyReason', () => {
  it.each([
    { source: 'the shell passes one', start: dropReason, set: passReason, clear: dropReason },
    {
      source: 'the chat’s branch is locked',
      start: unlockFolder,
      set: lockFolder,
      clear: unlockFolder,
    },
  ])('gives the reason only while $source', ({ start, set, clear }) => {
    start()
    const { result } = renderHook(() => useReadOnlyReason('t'))
    expect(result.current).toBeNull()

    act(() => void set())
    expect(result.current).toBe(REASON)

    act(() => void clear())
    expect(result.current).toBeNull()
  })

  it('is null for a buffer with no chat', () => {
    lockFolder()
    const { result } = renderHook(() => useReadOnlyReason(undefined))
    expect(result.current).toBeNull()
  })
})
