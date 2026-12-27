import { request } from '@crowbar/pane-sdk'
import type { ChangesStatus } from '@/changes/feed/changes-status'
import type { MergeStrategy } from '@/changes/merge/strategy/merge-strategy'
import { inPieces } from '@/listing/in-pieces'

const ACTION = {
  status: 'git.status',
  merge: 'git.merge',
  stage: 'git.stage',
  commit: 'git.commit',
  strategy: 'git.set-merge-strategy',
} as const

interface CommitRequest {
  message: string
  paths: readonly string[]
  skipped: readonly string[]
}

export async function getChanges(folderId: string): Promise<ChangesStatus> {
  return (await request(ACTION.status, { workspace: folderId })) as ChangesStatus
}

export async function commitChanges(folderId: string, draft: CommitRequest): Promise<void> {
  const leaving = inPieces(draft.skipped)
  const adding = inPieces(draft.paths)
  const last = { paths: adding.pop(), skipped: leaving.pop() }
  const ahead = [
    ...leaving.map((skipped) => ({ paths: [], skipped })),
    ...adding.map((paths) => ({ paths, skipped: [] })),
  ]
  for (const piece of ahead) await request(ACTION.stage, { workspace: folderId, ...piece })
  await request(ACTION.commit, { workspace: folderId, message: draft.message, ...last })
}

export async function mergeIntoParent(folderId: string): Promise<void> {
  await request(ACTION.merge, { workspace: folderId })
}

export async function setMergeStrategy(folderId: string, strategy: MergeStrategy): Promise<void> {
  await request(ACTION.strategy, { workspace: folderId, strategy })
}
