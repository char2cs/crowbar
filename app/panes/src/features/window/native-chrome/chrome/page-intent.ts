import type { NativeChromeIntent } from '@/features/window/native-chrome/chrome/native-chrome-intent'

export type PageIntent = Extract<
  NativeChromeIntent,
  {
    type:
      | 'selectRow'
      | 'selectProject'
      | 'renameProject'
      | 'toggleFold'
      | 'rowMenu'
      | 'rowDrag'
      | 'dragRow'
      | 'moveRow'
      | 'openSettings'
      | 'toggleProvider'
      | 'toggleProviderTools'
      | 'reorderProviders'
      | 'removeProvider'
      | 'setDefaultPermission'
      | 'setExtensionEnabled'
      | 'approveGrant'
      | 'revokeGrant'
      | 'acceptUpdate'
      | 'setExtensionSetting'
      | 'toggleDir'
      | 'openFile'
  }
>
