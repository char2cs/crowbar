<<<<<<< HEAD:app/panes/src/components/layout/draft/draft-prompt.ts
import type { PermissionLevel } from '@/features/agent/api/provider/permission-level'
import type { DraftFile } from '@/features/agent/composer/draft/persist/draft-file'
import type { LandingChatPresentation } from '@/features/settings/lib/chat/landing-chat-presentation'
=======
import type { PermissionLevel } from '@/features/agent/api/provider/permission-level'
import type { DraftFile } from '@/features/agent/composer/draft/persist/draft-file'
import type { LandingChatPresentation } from '@/features/settings/lib/chat/landing-chat-presentation'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/components/layout/draft-prompt.ts

export interface DraftPrompt {
  text: string
  provider: string
  model: string
  effort: string
  permissionLevel?: PermissionLevel | ''
  presentation?: LandingChatPresentation
  files?: DraftFile[]
}
