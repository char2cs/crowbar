import { request } from '@crowbar/pane-sdk'
import type { ChangesStatus } from '@/changes/feed/changes-status'
import type { FolderMark } from '@/changes/tree/node/folder-mark'
import type { MergeOutcome } from '@/changes/merge/merge-outcome'
import type { MergeStrategy } from '@/changes/merge/strategy/merge-strategy'
import type { ViewedMarks } from '@/changes/viewed/viewed-marks'

const ACTION = {
  status: 'git.status',
  merge: 'git.merge',
  commit: 'git.commit',
  strategy: 'git.set-merge-strategy',
  viewed: 'git.viewed',
} as const

interface CommitDraft {
  message: string
  paths: readonly string[]
  skipped: readonly string[]
}

export async function getChanges(folderId: string): Promise<ChangesStatus> {
  return (await request(ACTION.status, { workspace: folderId })) as ChangesStatus
}

export async function getViewed(folderId: string): Promise<ViewedMarks> {
  const raw = (await request(ACTION.viewed, { workspace: folderId })) as ViewedMarks | null
  return raw ?? {}
}

export async function markViewed(
  folderId: string,
  marks: readonly FolderMark[],
): Promise<ViewedMarks> {
  const raw = (await request(ACTION.viewed, {
    workspace: folderId,
    mark: marks,
  })) as ViewedMarks | null
  return raw ?? {}
}

export async function clearViewed(
  folderId: string,
  marks: readonly FolderMark[],
): Promise<ViewedMarks> {
  const raw = (await request(ACTION.viewed, {
    workspace: folderId,
    clear: marks.map((mark) => mark.path),
  })) as ViewedMarks | null
  return raw ?? {}
}

export async function commitChanges(folderId: string, draft: CommitDraft): Promise<void> {
  await request(ACTION.commit, { workspace: folderId, ...draft })
}

export async function mergeIntoParent(folderId: string): Promise<MergeOutcome> {
  return (await request(ACTION.merge, { workspace: folderId })) as MergeOutcome
}

export async function setMergeStrategy(folderId: string, strategy: MergeStrategy): Promise<void> {
  await request(ACTION.strategy, { workspace: folderId, strategy })
}
