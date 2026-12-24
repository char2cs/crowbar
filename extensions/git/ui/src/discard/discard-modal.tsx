import { modal } from '@crowbar/pane-sdk'
import { useEffect, useState } from 'react'
import { CheckBox } from '@/review/control/check-box'
import {
  CANCEL_LABEL,
  CONFIRM_LABEL,
  DISCARD_LEAD,
  DISCARD_TITLE,
  FAILED_LABEL,
  discardSubject,
  dropBranchLabel,
  riskSummary,
} from './discard-copy'
import type { DiscardRisk } from '@/discard/risk/discard-risk'
import { useDiscardRisk } from './use-discard-risk'
import { DISCARD_CONSENT } from '@/discard/risk/work-at-risk'
import { useDialogPage } from '@/discard/use-dialog-page'
import '@/discard/confirm.css'

export function DiscardModal() {
  const [dropBranch, setDropBranch] = useState(false)
  const fitted = useDialogPage()
  const load = useDiscardRisk({ dropBranch })
  const risk = load.status === 'ready' ? load.risk : undefined
  const label = risk?.label

  useEffect(() => {
    if (label !== undefined) modal.setTitle(DISCARD_TITLE)
  }, [label])

  return (
    <section ref={fitted} className="dc-root">
      {load.status === 'failed' && <p role="alert">{FAILED_LABEL}</p>}
      {risk && <RiskBody risk={risk} dropBranch={dropBranch} onDropBranch={setDropBranch} />}
      <footer>
        <button type="button" onClick={() => modal.close()}>
          {CANCEL_LABEL}
        </button>
        <button
          type="button"
          data-destructive
          disabled={risk === undefined}
          onClick={() => modal.close({ value: { dropBranch }, consent: DISCARD_CONSENT })}
        >
          {CONFIRM_LABEL}
        </button>
      </footer>
    </section>
  )
}

interface RiskBodyProps {
  risk: DiscardRisk
  dropBranch: boolean
  onDropBranch: (dropBranch: boolean) => void
}

function RiskBody({ risk, dropBranch, onDropBranch }: RiskBodyProps) {
  return (
    <>
      {DISCARD_LEAD.map((line) => (
        <p key={line}>{line}</p>
      ))}
      <p data-subject>{discardSubject(risk.label)}</p>
      <p>{riskSummary(risk)}</p>
      {!risk.defaultBranch && (
        <label>
          <CheckBox checked={dropBranch} onChange={(event) => onDropBranch(event.target.checked)} />
          {dropBranchLabel(risk.branch)}
        </label>
      )}
    </>
  )
}
