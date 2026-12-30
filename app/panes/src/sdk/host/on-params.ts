import { page } from '../page-api.js'
import type { PaneParams } from '../pane/pane-params.js'

function sameParams(held: PaneParams, told: PaneParams): boolean {
  const names = Object.keys(told)
  const sameSize = Object.keys(held).length === names.length
  return sameSize && names.every((name) => held[name] === told[name])
}

export function onParams(listener: (params: PaneParams) => void): () => void {
  let known: PaneParams | undefined
  return page().followParams((params) => {
    const before = known
    known = params
    if (before && !sameParams(before, params)) listener(params)
  })
}
