import type { IdentityDto } from '../types/identity-dto'
import { callGit, GIT_ACTION } from './git-call'

export async function getIdentity(wsId: string): Promise<IdentityDto> {
  return callGit<IdentityDto>(GIT_ACTION.identity, { workspace: wsId })
}
