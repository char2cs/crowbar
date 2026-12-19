import type { PermissionLevel } from '@/features/agent/api/provider/permission-level'
import type { DraftFile } from '@/features/agent/composer/draft/persist/draft-file'
import type { LandingChatPresentation } from '@/features/settings/lib/chat/landing-chat-presentation'

export interface DraftPrompt {
  text: string
  provider: string
  model: string
  effort: string
  permissionLevel?: PermissionLevel | ''
  presentation?: LandingChatPresentation
  files?: DraftFile[]
}
