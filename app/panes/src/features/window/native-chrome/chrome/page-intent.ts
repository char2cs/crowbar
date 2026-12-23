import type { NativeChromeIntent } from '@/features/window/native-chrome/chrome/native-chrome-intent'

export type PageIntent = Extract<
  NativeChromeIntent,
  {
    type:
      | 'selectRow'
      | 'selectProject'
      | 'toggleFold'
      | 'openSettings'
      | 'toggleProvider'
      | 'toggleProviderTools'
      | 'reorderProviders'
      | 'setDefaultPermission'
      | 'setExtensionEnabled'
      | 'approveGrant'
      | 'revokeGrant'
      | 'toggleDir'
      | 'openFile'
  }
>
