import { modal, request } from '@crowbar/pane-sdk'
import { useEffect, useState } from 'react'
import { followComputer } from '@/frame/follow-computer'
import {
  DISCARD_CONSENT,
  FOLDER_LABEL_ACTION,
  WORK_AT_RISK_ACTION,
} from '@/discard/risk/work-at-risk'
import type { BranchRisk } from '@/discard/risk/branch-risk'
import type { RemoveRepoStep } from './remove-repo-step'
import { isRepoRisk, type RepoRisk } from './repo-risk'

const KEEP_CONSENT = 'keep-work-at-risk'
const FAILED: RemoveRepoStep = 'failed'
const CONFIRM: RemoveRepoStep = 'confirm'

interface RemoveRepo {
  label: string | undefined
  step: RemoveRepoStep
  branches: BranchRisk[]
  threads: number
  confirm: () => Promise<void>
  retryLabel: () => void
  deleteAnyway: () => void
}

export function useRemoveRepo(): RemoveRepo {
  const [step, setStep] = useState<RemoveRepoStep>(CONFIRM)
  const [risk, setRisk] = useState<RepoRisk>()
  const [label, setLabel] = useState<string>()

  useFollowedLabel(setLabel, setStep)

  async function confirm() {
    setStep('checking')
    const read = await readRisk()
    setRisk(read)
    settle(read, setStep)
  }

  function keepRetried(read: string) {
    setLabel(read)
    setStep(CONFIRM)
  }

  function retryLabel() {
    setStep('checking')
    watchLabel(keepRetried, () => setStep(FAILED))
  }

  function deleteAnyway() {
    modal.close({ value: {}, consent: DISCARD_CONSENT, 'resume-consent': KEEP_CONSENT })
  }

  return {
    label,
    step,
    branches: risk?.branches ?? [],
    threads: risk?.threads ?? 0,
    confirm,
    retryLabel,
    deleteAnyway,
  }
}

type SetStep = (next: RemoveRepoStep | ((current: RemoveRepoStep) => RemoveRepoStep)) => void

function mended(current: RemoveRepoStep): RemoveRepoStep {
  return current === FAILED ? CONFIRM : current
}

function keeping(setLabel: (label: string) => void, setStep: SetStep): (read: string) => void {
  return (read) => {
    setLabel(read)
    setStep(mended)
  }
}

function useFollowedLabel(setLabel: (label: string) => void, setStep: SetStep): void {
  useEffect(
    () => followLabel(keeping(setLabel, setStep), () => setStep(FAILED)),
    [setLabel, setStep],
  )
}

function followLabel(onLabel: (label: string) => void, onFailed: () => void): () => void {
  let stop = watchLabel(onLabel, onFailed)
  const unfollow = followComputer(() => {
    stop()
    stop = watchLabel(onLabel, onFailed)
  })
  return () => {
    stop()
    unfollow()
  }
}

function settle(risk: RepoRisk | undefined, setStep: (step: RemoveRepoStep) => void): void {
  if (risk === undefined) {
    setStep(FAILED)
    return
  }
  if (risk.uncommittedFiles + risk.unmergedCommits === 0) {
    modal.close({ value: {} })
    return
  }
  setStep('risk')
}

async function readRisk(): Promise<RepoRisk | undefined> {
  try {
    const risk = await request(WORK_AT_RISK_ACTION, {})
    return isRepoRisk(risk) ? risk : undefined
  } catch {
    return undefined
  }
}

async function fetchLabel(): Promise<string> {
  const label = await request(FOLDER_LABEL_ACTION, {})
  if (typeof label !== 'string') throw new Error('unexpected folder-label response')
  return label
}

function watchLabel(onLabel: (label: string) => void, onFailed: () => void): () => void {
  let current = true
  fetchLabel().then(
    (label) => {
      if (current) onLabel(label)
    },
    () => {
      if (current) onFailed()
    },
  )
  return () => {
    current = false
  }
}
