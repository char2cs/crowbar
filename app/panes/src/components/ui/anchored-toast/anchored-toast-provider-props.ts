import type { Toast } from '@base-ui/react/toast'
import type React from 'react'

export interface AnchoredToastProviderProps extends Toast.Provider.Props {
  portalProps?: React.ComponentProps<typeof Toast.Portal>
}
