import { useState } from 'react'
import { pathsToCommit } from './commit-selection'
import { toggleMember } from '@/changes/tree/rows/toggle-member'
import type { CommitDraft } from './commit-draft'

export function useCommitDraft(uncommitted: readonly string[]): CommitDraft {
  const [message, setMessage] = useState('')
  const [skipped, setSkipped] = useState<ReadonlySet<string>>(new Set())

  const clear = () => {
    setMessage('')
    setSkipped(new Set())
  }

  return {
    message,
    skipped,
    paths: pathsToCommit(uncommitted, skipped),
    setMessage,
    togglePath: (path) => setSkipped((current) => toggleMember(current, path)),
    clear,
  }
}
