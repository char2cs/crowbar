import { request } from '@crowbar/pane-sdk'
import type { RepoRisk } from '@/removerepo/repo-risk'

const WORK_AT_RISK_ACTION = 'git.work-at-risk'

export async function fetchRepoRisk(folder: string): Promise<RepoRisk> {
  return (await request(WORK_AT_RISK_ACTION, { folder })) as RepoRisk
}
