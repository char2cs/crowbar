import type { ViewedChange } from '@/frame/viewed-change'
import type { ViewedMap } from '@/review/viewed/model/viewed-map'
import { callGit, GIT_ACTION } from './git-call'

export async function getViewed(wsId: string): Promise<ViewedMap> {
  const raw = await callGit<ViewedMap | null>(GIT_ACTION.viewed, { workspace: wsId })
  return raw ?? {}
}

export async function setViewed(wsId: string, change: ViewedChange): Promise<ViewedMap> {
  const edit = change.viewed
    ? { mark: change.files }
    : { clear: change.files.map((file) => file.path) }
  const raw = await callGit<ViewedMap | null>(GIT_ACTION.viewed, { workspace: wsId, ...edit })
  return raw ?? {}
}
