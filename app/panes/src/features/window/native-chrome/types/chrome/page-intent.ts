import type { NativeChromeIntent } from '@/features/window/native-chrome/types/chrome/native-chrome-intent'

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
      | 'toggleDir'
      | 'openFile'
  }
>
