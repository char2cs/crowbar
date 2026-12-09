import { modal } from '@crowbar/pane-sdk'
import { useEffect } from 'react'
import { useRemoveRepo } from '@/removerepo/use-remove-repo'

const CASCADE_LEAD = [
  'All workspaces in this repository will be deleted.',
  'Every worktree Crowbar created for them is removed from disk.',
]

const RISK_LEAD = [
  'This work exists nowhere else — not on another branch, a remote or a tag.',
  'Deleting removes it for good. Your own checkout is never touched.',
]

export function RemoveRepoModal() {
  const { label, step, confirm, deleteAnyway } = useRemoveRepo(modal.params().folder)
  const atRisk = step === 'risk'

  useEffect(() => {
    if (label === undefined) return
    modal.setTitle(
      atRisk ? `Delete repository “${label}” and lose work?` : `Delete repository “${label}”?`,
    )
  }, [label, atRisk])

  return (
    <section>
      {step === 'failed' && <p role="alert">Could not read the work at risk</p>}
      {(atRisk ? RISK_LEAD : CASCADE_LEAD).map((line) => (
        <p key={line}>{line}</p>
      ))}
      <footer>
        <button type="button" onClick={() => modal.close()}>
          Cancel
        </button>
        <button
          type="button"
          disabled={step === 'checking'}
          onClick={atRisk ? deleteAnyway : confirm}
        >
          {atRisk ? 'Delete anyway' : 'Delete repository'}
        </button>
      </footer>
    </section>
  )
}
