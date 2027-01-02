import { request } from '@crowbar/pane-sdk'
import { useEffect, useState } from 'react'
import { isMoveOptions, type MoveOptions } from './move-options'

const OPTIONS_ACTION = 'git.move-to-branch-options'

const FAILED: MoveLoad = { status: 'failed' }

type MoveLoad =
  { status: 'loading' } | { status: 'failed' } | { status: 'ready'; options: MoveOptions }

export function useMoveOptions(): MoveLoad {
  const [load, setLoad] = useState<MoveLoad>({ status: 'loading' })

  useEffect(() => watchOptions(setLoad), [])

  return load
}

function watchOptions(onLoad: (load: MoveLoad) => void): () => void {
  let current = true
  const publish = (load: MoveLoad) => {
    if (current) onLoad(load)
  }
  request(OPTIONS_ACTION, {}).then(
    (options) => publish(isMoveOptions(options) ? { status: 'ready', options } : FAILED),
    () => publish(FAILED),
  )
  return () => {
    current = false
  }
}
