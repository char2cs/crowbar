import { callGit, GIT_ACTION } from './git-call'

export interface IdentityDTO {
  login: string
  displayName: string
  avatarUrl: string
}

export async function getIdentity(wsId: string): Promise<IdentityDTO> {
  return callGit<IdentityDTO>(GIT_ACTION.identity, { workspace: wsId })
}
