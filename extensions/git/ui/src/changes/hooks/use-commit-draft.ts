import { useState } from 'react'
import { pathsToCommit } from '../lib/commit-selection'
import { toggleMember } from '../lib/toggle-member'
import type { CommitDraft } from '../types/commit-draft'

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
