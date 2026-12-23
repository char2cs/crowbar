import { parsePatchFiles } from '@pierre/diffs'
import type { CodeViewItem, FileDiffMetadata } from '@pierre/diffs'

export const MAX_TURN_DIFF_PREVIEW_CHARS = 250_000

const FNV_OFFSET = 0x811c9dc5
const FNV_PRIME = 0x01000193

function fingerprint(text: string): number {
  const hash = text
    .split('')
    .reduce((acc, char) => Math.imul(acc ^ char.charCodeAt(0), FNV_PRIME), FNV_OFFSET)
  return hash >>> 0
}

function unprefixed(file: FileDiffMetadata, target: string): FileDiffMetadata {
  const bare = file.name.replace(/^b\//, '')
  const name = target === `/${bare}` ? target : bare
  const prev = file.prevName?.replace(/^a\//, '')
  const alreadyBare = bare === file.name
  const renamed = prev !== undefined && prev !== bare
  if (alreadyBare || renamed) return file
  return { ...file, name, prevName: undefined, type: prev === undefined ? file.type : 'change' }
}

function diffItems(diff: string, turnId: string, target: string): CodeViewItem<undefined>[] {
  const version = fingerprint(diff)
  const patches = parsePatchFiles(diff, `${turnId}:${version}`, true)
  const bare = !/^diff --git /m.test(diff)
  const files = patches.flatMap((patch, patchIndex) =>
    patch.files.map((fileDiff) => ({ patchIndex, fileDiff })),
  )
  return files.map(({ patchIndex, fileDiff }, index) => ({
    id: `${turnId}:${patchIndex}:${index}`,
    type: 'diff' as const,
    fileDiff: bare ? unprefixed(fileDiff, target) : fileDiff,
    version,
  }))
}

export function parseTurnDiff(
  diff: string,
  turnId: string,
  target = '',
): CodeViewItem<undefined>[] {
  if (!diff || diff.length > MAX_TURN_DIFF_PREVIEW_CHARS) return []

  try {
    return diffItems(diff, turnId, target)
  } catch {
    return []
  }
}
