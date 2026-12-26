import { execFileSync } from 'node:child_process'

const FALLBACK_REVISION = 'dev'

export function gitRevision(): string {
  try {
    return execFileSync('git', ['rev-parse', '--short', 'HEAD']).toString().trim()
  } catch {
    return FALLBACK_REVISION
  }
}
