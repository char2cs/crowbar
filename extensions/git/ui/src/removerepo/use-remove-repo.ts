import { modal } from '@crowbar/pane-sdk'
import { useState } from 'react'
import type { RemoveRepoStep } from '@/removerepo/remove-repo-step'
import { fetchRepoRisk } from '@/removerepo/work-at-risk-api'

const DISCARD_CONSENT = 'discard-work-at-risk'
const KEEP_CONSENT = 'keep-work-at-risk'

interface RemoveRepo {
  step: RemoveRepoStep
  confirm: () => Promise<void>
  deleteAnyway: () => void
}

export function useRemoveRepo(folder: string): RemoveRepo {
  const [step, setStep] = useState<RemoveRepoStep>('confirm')

  async function confirm() {
    setStep('checking')
    try {
      const risk = await fetchRepoRisk(folder)
      if (risk.uncommittedFiles + risk.unmergedCommits === 0) {
        modal.close({ value: {} })
        return
      }
      setStep('risk')
    } catch {
      setStep('failed')
    }
  }

  function deleteAnyway() {
    modal.close({ value: {}, consent: DISCARD_CONSENT, 'resume-consent': KEEP_CONSENT })
  }

  return { step, confirm, deleteAnyway }
}
