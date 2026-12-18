import type { IdentityDto } from '@/review/identity/identity-dto'
import type { ReviewMessage } from '@/review/thread/model/review-message'
import type { AuthorDisplay } from './author-display'

const AGENT_NAME = 'Agent'

const UNKNOWN_AUTHOR = 'Unknown'

function agentDisplay(message: ReviewMessage): AuthorDisplay {
  return { name: AGENT_NAME, login: null, avatarUrl: message.avatarUrl ?? null, isAgent: true }
}

function ownDisplay(message: ReviewMessage, identity: IdentityDto): AuthorDisplay {
  return {
    name: identity.displayName || identity.login,
    login: identity.login,
    avatarUrl: message.avatarUrl ?? (identity.avatarUrl || null),
    isAgent: false,
  }
}

function viewerOf(
  login: string | null,
  identity: IdentityDto | null | undefined,
): IdentityDto | null {
  return identity && identity.login === login ? identity : null
}

export function resolveAuthorDisplay(
  message: ReviewMessage,
  identity: IdentityDto | null | undefined,
): AuthorDisplay {
  if (message.isAgent) return agentDisplay(message)
  const login = message.author ?? null
  const viewer = viewerOf(login, identity)
  if (viewer) return ownDisplay(message, viewer)
  return {
    name: login ?? UNKNOWN_AUTHOR,
    login,
    avatarUrl: message.avatarUrl ?? null,
    isAgent: false,
  }
}
