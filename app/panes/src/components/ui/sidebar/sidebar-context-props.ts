import type { Dispatch, SetStateAction } from 'react'

export type SidebarContextProps = {
  state: 'expanded' | 'collapsed'
  open: boolean
  setOpen: Dispatch<SetStateAction<boolean>>
  toggleSidebar: VoidFunction
}
