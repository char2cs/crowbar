import type { PermissionLevel } from '@/core/entities/wire/chat/permission-level'
import type { DraftFile } from '@/features/agent/composer/draft/persist/draft-file'
import type { ChatPlacement } from '@/features/panes/types/chat-placement'
import type { LandingChatPresentation } from '@/features/settings/lib/landing-chat-presentation'

export interface DraftPrompt {
  text: string
  provider: string
  model: string
  effort: string
  permissionLevel?: PermissionLevel | ''
  presentation?: LandingChatPresentation
  files?: DraftFile[]
  placement?: ChatPlacement
}
