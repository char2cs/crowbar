import { modal, request } from '@crowbar/pane-sdk'
import { useState } from 'react'
import type { MoveOptions } from './move-options'
import { CHECK_FAILED } from './move-to-branch-copy'

const CHECK_ACTION = 'git.move-to-branch-check'

interface MoveForm {
  name: string
  repository: string
  problem: string
  ready: boolean
  setName: (name: string) => void
  setRepository: (repository: string) => void
  confirm: () => Promise<void>
}

export function useMoveForm({ inRepository, repositories }: MoveOptions): MoveForm {
  const chosen = !inRepository && repositories.length === 1 ? repositories[0]?.key : ''
  const [name, setName] = useState('')
  const [repository, setRepository] = useState(chosen ?? '')
  const [problem, setProblem] = useState('')
  const [checking, setChecking] = useState(false)
  const ready = !checking && (inRepository || repository !== '')

  async function confirm() {
    if (!ready) return
    const values = { name: name.trim(), repository }
    setChecking(true)
    const found = await problemOf(values)
    setChecking(false)
    setProblem(found)
    if (found === '') modal.close({ value: values })
  }

  function rename(next: string) {
    setProblem('')
    setName(next)
  }

  function choose(next: string) {
    setProblem('')
    setRepository(next)
  }

  return {
    name,
    repository,
    problem,
    ready,
    setName: rename,
    setRepository: choose,
    confirm,
  }
}

async function problemOf(values: { name: string; repository: string }): Promise<string> {
  try {
    const verdict = (await request(CHECK_ACTION, values)) as { problem?: unknown } | null
    return typeof verdict?.problem === 'string' ? verdict.problem : CHECK_FAILED
  } catch {
    return CHECK_FAILED
  }
}
