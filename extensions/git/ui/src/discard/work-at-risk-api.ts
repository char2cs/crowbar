import { request } from '@crowbar/pane-sdk'
import type { DiscardRisk } from '@/discard/discard-risk'

const WORK_AT_RISK_ACTION = 'git.work-at-risk'

export async function fetchDiscardRisk(folder: string, dropBranch: boolean): Promise<DiscardRisk> {
  return (await request(WORK_AT_RISK_ACTION, { folder, dropBranch })) as DiscardRisk
}
