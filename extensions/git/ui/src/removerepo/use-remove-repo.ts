import { modal, request } from '@crowbar/pane-sdk'
import { useEffect, useState } from 'react'
import { DISCARD_CONSENT, WORK_AT_RISK_ACTION } from '@/discard/work-at-risk'
import type { RemoveRepoStep } from '@/removerepo/remove-repo-step'
import { isRepoRisk, type RepoRisk } from '@/removerepo/repo-risk'

const KEEP_CONSENT = 'keep-work-at-risk'

interface RemoveRepo {
  label: string | undefined
  step: RemoveRepoStep
  confirm: () => Promise<void>
  deleteAnyway: () => void
}

export function useRemoveRepo(folder: string): RemoveRepo {
  const [step, setStep] = useState<RemoveRepoStep>('confirm')
  const [label, setLabel] = useState<string>()

  useEffect(() => watchLabel(folder, setLabel, () => setStep('failed')), [folder])

  async function confirm() {
    setStep('checking')
    settle(await readRisk(folder), setStep)
  }

  function deleteAnyway() {
    modal.close({ value: {}, consent: DISCARD_CONSENT, 'resume-consent': KEEP_CONSENT })
  }

  return { label, step, confirm, deleteAnyway }
}

function settle(risk: RepoRisk | undefined, setStep: (step: RemoveRepoStep) => void): void {
  if (risk === undefined) {
    setStep('failed')
    return
  }
  if (risk.uncommittedFiles + risk.unmergedCommits === 0) {
    modal.close({ value: {} })
    return
  }
  setStep('risk')
}

async function fetchRisk(folder: string): Promise<RepoRisk> {
  const risk = await request(WORK_AT_RISK_ACTION, { folder })
  if (!isRepoRisk(risk)) throw new Error('unexpected work-at-risk response')
  return risk
}

async function readRisk(folder: string): Promise<RepoRisk | undefined> {
  try {
    return await fetchRisk(folder)
  } catch {
    return undefined
  }
}

function watchLabel(
  folder: string,
  onLabel: (label: string) => void,
  onFailed: () => void,
): () => void {
  let current = true
  fetchRisk(folder).then(
    (risk) => {
      if (current) onLabel(risk.label)
    },
    () => {
      if (current) onFailed()
    },
  )
  return () => {
    current = false
  }
}
