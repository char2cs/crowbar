import { modal } from '@crowbar/pane-sdk'
import { useEffect } from 'react'
import { CANCEL_LABEL, CONFIRM_LABEL, DISCARD_LEAD, FAILED_LABEL } from '@/discard/discard-copy'
import { BranchRisks } from './branch-risks'
import {
  CASCADE_LEAD,
  DELETE_LABEL,
  NAME_FAILED_LABEL,
  REMOVE_AT_RISK_TITLE,
  REMOVE_TITLE,
  repoSubject,
  threadsLine,
} from './remove-repo-copy'
import { useRemoveRepo } from './use-remove-repo'
import { useDialogPage } from '@/discard/use-dialog-page'
import '@/discard/confirm.css'

export function RemoveRepoModal() {
  const { label, step, branches, threads, confirm, retryLabel, deleteAnyway } = useRemoveRepo()
  const atRisk = step === 'risk'
  const unnamed = label === undefined
  const unready = step === 'checking' || (unnamed && step !== 'failed')
  const ask = unnamed ? retryLabel : confirm
  const fitted = useDialogPage()

  useEffect(() => {
    if (label === undefined) return
    modal.setTitle(atRisk ? REMOVE_AT_RISK_TITLE : REMOVE_TITLE)
  }, [label, atRisk])

  return (
    <section ref={fitted} className="dc-root">
      {step === 'failed' && <p role="alert">{unnamed ? NAME_FAILED_LABEL : FAILED_LABEL}</p>}
      {(atRisk ? DISCARD_LEAD : CASCADE_LEAD).map((line) => (
        <p key={line}>{line}</p>
      ))}
      {label !== undefined && <p data-subject>{repoSubject(label)}</p>}
      {atRisk && <BranchRisks branches={branches} />}
      {atRisk && threads > 0 && <p>{threadsLine(threads)}</p>}
      <footer>
        <button type="button" onClick={() => modal.close()}>
          {CANCEL_LABEL}
        </button>
        <button
          type="button"
          data-destructive
          disabled={unready}
          onClick={atRisk ? deleteAnyway : ask}
        >
          {atRisk ? CONFIRM_LABEL : DELETE_LABEL}
        </button>
      </footer>
    </section>
  )
}
