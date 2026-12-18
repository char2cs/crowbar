import type { NativeFilesEntry } from '@/features/window/native-chrome/types/screen/native-files-entry'
import type { ChatHeaderModel } from '@/features/tabs/hooks/header/chat-header-model'

export type NativeFiles = {
  header: ChatHeaderModel | null
  loading: boolean
  files: NativeFilesEntry[]
  expanded: string[]
  activePath: string | null
  compactFolders: boolean
}
