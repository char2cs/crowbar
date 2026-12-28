import type { ThemeMode } from '@/features/settings/types/theme-mode'
import type { PermissionLevel } from '@/core/entities/wire/chat/permission-level'
import type { DropMode } from '@/components/tree-dnd/drop-mode'
import type { ExtensionIntent } from '@/features/window/native-chrome/screen/settings/extension-intent'
import type { NativeSidebar } from '@/features/window/native-chrome/screen/native-sidebar'

type RowRect = { x: number; y: number; width: number; height: number }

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
  | { type: 'renameProject'; id: string; name: string }
  | { type: 'selectHost'; id: string }
  | { type: 'toggleFold'; id: string }
  | { type: 'rowMenu'; rowId: string; rect: RowRect; actions: NativeSidebar['actions'][string] }
  | { type: 'rowAction'; rowId: string; actionId: string }
  | { type: 'rowDrag'; active: boolean }
  | { type: 'dragRow'; rowId: string | null }
  | { type: 'moveRow'; rowId: string; targetId: string; position: DropMode }
  | { type: 'toggleProvider'; id: string; enabled: boolean }
  | { type: 'toggleProviderTools'; id: string; enabled: boolean }
  | { type: 'reorderProviders'; ids: string[] }
  | { type: 'removeProvider'; id: string }
  | { type: 'setDefaultPermission'; level: PermissionLevel }
  | ExtensionIntent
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
