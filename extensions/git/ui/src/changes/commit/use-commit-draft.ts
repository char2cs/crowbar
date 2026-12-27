import { useState } from 'react'
import { toggleMember } from '@/changes/tree/toggle-member'
import type { CommitDraft } from './commit-draft'

export function useCommitDraft(): CommitDraft {
  const [message, setMessage] = useState('')
  const [skipped, setSkipped] = useState<ReadonlySet<string>>(new Set())

  const clear = () => {
    setMessage('')
    setSkipped(new Set())
  }

  return {
    message,
    skipped,
    setMessage,
    togglePath: (path) => setSkipped((current) => toggleMember(current, path)),
    clear,
  }
}
