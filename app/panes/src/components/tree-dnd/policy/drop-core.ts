import { DROP_MODE, type DropMode } from '../drop-mode'
import type { AllowedModes } from '../allowed-modes'

export const NO_MODES: AllowedModes = { before: false, after: false, into: false }
export const ALL_MODES: AllowedModes = { before: true, after: true, into: true }

export const EDGE_BAND_HEAVY = 0.3

export function anyModeAllowed(allowed: AllowedModes): boolean {
  return allowed.before || allowed.after || allowed.into
}

const ROW_MIDPOINT_RATIO = 0.5

function modeAtRatio(ratio: number, allowed: AllowedModes, edgeBand: number): DropMode {
  if (!allowed.into) return ratio < ROW_MIDPOINT_RATIO ? DROP_MODE.before : DROP_MODE.after
  if (!allowed.before && !allowed.after) return DROP_MODE.into
  if (ratio < edgeBand) return DROP_MODE.before
  if (ratio > 1 - edgeBand) return DROP_MODE.after
  return DROP_MODE.into
}

export function dropModeAt(
  ratio: number,
  allowed: AllowedModes,
  edgeBand: number,
): DropMode | null {
  const mode = modeAtRatio(ratio, allowed, edgeBand)
  return allowed[mode] ? mode : null
}

export function sameDrop<R extends { kind: string; id: string; mode: DropMode }>(
  a: R | null,
  b: R | null,
): boolean {
  if (a === null || b === null) return a === b
  return a.id === b.id && a.kind === b.kind && a.mode === b.mode
}
