import { modal, request } from '@crowbar/pane-sdk'
import { useEffect, useState } from 'react'
import type { RemoveRepoStep } from '@/removerepo/remove-repo-step'
import type { RepoRisk } from '@/removerepo/repo-risk'

const WORK_AT_RISK_ACTION = 'git.work-at-risk'
const DISCARD_CONSENT = 'discard-work-at-risk'
const KEEP_CONSENT = 'keep-work-at-risk'

interface RemoveRepo {
  label: string | undefined
  step: RemoveRepoStep
  confirm: () => Promise<void>
  deleteAnyway: () => void
}

const CLEAR = 'clear'

type Reading = typeof CLEAR | 'risk' | 'failed'

export function useRemoveRepo(folder: string): RemoveRepo {
  const [step, setStep] = useState<RemoveRepoStep>('confirm')
  const [label, setLabel] = useState<string>()

  useEffect(() => watchLabel(folder, setLabel), [folder])

  async function confirm() {
    setStep('checking')
    settle(await readRisk(folder), setStep)
  }

  function deleteAnyway() {
    modal.close({ value: {}, consent: DISCARD_CONSENT, 'resume-consent': KEEP_CONSENT })
  }

  return { label, step, confirm, deleteAnyway }
}

function settle(reading: Reading, setStep: (step: RemoveRepoStep) => void): void {
  if (reading === CLEAR) {
    modal.close({ value: {} })
    return
  }
  setStep(reading)
}

function fetchRisk(folder: string): Promise<RepoRisk> {
  return request(WORK_AT_RISK_ACTION, { folder }) as Promise<RepoRisk>
}

async function readRisk(folder: string): Promise<Reading> {
  try {
    const risk = await fetchRisk(folder)
    return risk.uncommittedFiles + risk.unmergedCommits === 0 ? CLEAR : 'risk'
  } catch {
    return 'failed'
  }
}

function watchLabel(folder: string, onLabel: (label: string) => void): () => void {
  let current = true
  const publish = (risk: RepoRisk) => {
    if (current) onLabel(risk.label)
  }
  fetchRisk(folder).then(publish, () => undefined)
  return () => {
    current = false
  }
}
