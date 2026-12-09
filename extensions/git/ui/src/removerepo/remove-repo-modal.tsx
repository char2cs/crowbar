import { modal } from '@crowbar/pane-sdk'
import { useEffect } from 'react'
import {
  CANCEL_LABEL,
  CASCADE_LEAD,
  CONFIRM_LABEL,
  FAILED_LABEL,
  RISK_CONFIRM_LABEL,
  RISK_LEAD,
  confirmTitle,
  riskTitle,
} from '@/removerepo/remove-repo-copy'
import { useRemoveRepo } from '@/removerepo/use-remove-repo'
import { useRepoLabel } from '@/removerepo/use-repo-label'

export function RemoveRepoModal() {
  const folder = modal.params().folder
  const label = useRepoLabel(folder)
  const { step, confirm, deleteAnyway } = useRemoveRepo(folder)
  const atRisk = step === 'risk'

  useEffect(() => {
    if (label === undefined) return
    modal.setTitle(atRisk ? riskTitle(label) : confirmTitle(label))
  }, [label, atRisk])

  const lead = atRisk ? RISK_LEAD : CASCADE_LEAD

  return (
    <section>
      {step === 'failed' && <p role="alert">{FAILED_LABEL}</p>}
      {lead.map((line) => (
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
          {atRisk ? RISK_CONFIRM_LABEL : CONFIRM_LABEL}
        </button>
      </footer>
    </section>
  )
}
