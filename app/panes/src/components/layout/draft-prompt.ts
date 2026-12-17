import type { PermissionLevel } from '@/features/agent/api/agent-providers-api'
import type { DraftFile } from '@/features/agent/composer/lib/draft-files'
import type { LandingChatPresentation } from '@/features/settings/lib/landing-chat-presentation'

export interface DraftPrompt {
  text: string
  provider: string
  model: string
  effort: string
  permissionLevel?: PermissionLevel | ''
  presentation?: LandingChatPresentation
  files?: DraftFile[]
}
