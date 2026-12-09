import { modal } from '@crowbar/pane-sdk'
import { useEffect } from 'react'
import { CANCEL_LABEL, CONFIRM_LABEL, DISCARD_LEAD, FAILED_LABEL } from '@/discard/discard-copy'
import {
  CASCADE_LEAD,
  DELETE_LABEL,
  removeAtRiskTitle,
  removeTitle,
} from '@/removerepo/remove-repo-copy'
import { useRemoveRepo } from '@/removerepo/use-remove-repo'

export function RemoveRepoModal() {
  const { label, step, confirm, deleteAnyway } = useRemoveRepo(modal.params().folder)
  const atRisk = step === 'risk'

  useEffect(() => {
    if (label === undefined) return
    modal.setTitle(atRisk ? removeAtRiskTitle(label) : removeTitle(label))
  }, [label, atRisk])

  return (
    <section>
      {step === 'failed' && <p role="alert">{FAILED_LABEL}</p>}
      {(atRisk ? DISCARD_LEAD : CASCADE_LEAD).map((line) => (
        <p key={line}>{line}</p>
      ))}
      <footer>
        <button type="button" onClick={() => modal.close()}>
          {CANCEL_LABEL}
        </button>
        <button
          type="button"
          disabled={step === 'checking'}
          onClick={atRisk ? deleteAnyway : confirm}
        >
          {atRisk ? CONFIRM_LABEL : DELETE_LABEL}
        </button>
      </footer>
    </section>
  )
}
