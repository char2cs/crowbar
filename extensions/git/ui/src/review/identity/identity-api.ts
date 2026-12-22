import type { IdentityDto } from '@/review/identity/identity-dto'
import { callGit, GIT_ACTION } from '../gitcall/git-call'

export async function getIdentity(wsId: string): Promise<IdentityDto> {
  return callGit<IdentityDto>(GIT_ACTION.identity, { workspace: wsId })
}
