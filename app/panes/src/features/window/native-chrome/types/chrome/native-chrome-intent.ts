<<<<<<< HEAD:app/panes/src/features/window/native-chrome/types/chrome/native-chrome-intent.ts
import type { ThemeMode } from '@/features/settings/types/state/theme-mode'
import type { PermissionLevel } from '@/features/agent/api/provider/permission-level'
=======
import type { ThemeMode } from '@/features/settings/types/state/theme-mode'
import type { PermissionLevel } from '@/features/agent/api/provider/permission-level'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/window/native-chrome/types/native-chrome-intent.ts

export type NativeChromeIntent =
  | { type: 'start' }
  | { type: 'dismiss' }
  | { type: 'back' }
  | { type: 'confirmFingerprint' }
  | { type: 'submitAddress'; name: string; address: string }
  | { type: 'submitCode'; code: string }
  | { type: 'tap'; id: string }
  | { type: 'openChatList'; seq?: number }
  | { type: 'closeChatList'; seq?: number }
  | { type: 'openIde'; seq?: number }
  | { type: 'closeIde'; seq?: number }
  | { type: 'selectRow'; id: string }
  | { type: 'newThread' }
  | { type: 'selectProject'; id: string }
  | { type: 'selectHost'; id: string }
  | { type: 'toggleFold'; id: string }
  | { type: 'toggleProvider'; id: string; enabled: boolean }
  | { type: 'toggleProviderTools'; id: string; enabled: boolean }
  | { type: 'reorderProviders'; ids: string[] }
  | { type: 'setDefaultPermission'; level: PermissionLevel }
  | { type: 'setThemeMode'; mode: ThemeMode }
  | { type: 'setTheme'; id: string }
  | { type: 'openSettings' }
  | { type: 'closeSettings' }
  | { type: 'openFiles'; seq?: number }
  | { type: 'closeFiles'; seq?: number }
  | { type: 'toggleDir'; path: string }
  | { type: 'openFile'; path: string }
  | { type: 'selectTab'; id: string }
  | { type: 'closeTab'; id: string }
  | { type: 'newTab'; actionId: string }
  | { type: 'selectModel'; providerId: string; modelId: string }
  | { type: 'setEffort'; effort: string }
  | { type: 'setPermissionLevel'; level: PermissionLevel }
  | { type: 'closeModelPicker' }
  | { type: 'pickPlusItem'; id: string }
  | { type: 'closePlusMenu' }
  | { type: 'pickAttachSource'; id: string }
  | { type: 'removeAttachFile'; id: string }
  | { type: 'retryAttachFile'; id: string }
  | { type: 'attachFiles' }
  | { type: 'closeAttachSheet' }
  | { type: 'jumpToLatest'; owner: string }
  | { type: 'openHostPicker' }
  | { type: 'closeHostPicker' }
  | { type: 'addHost' }
  | { type: 'revokeHost'; id: string }
