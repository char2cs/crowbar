import type { Chat } from '@/core/entities/chat'
import type { Folder } from '@/core/entities/folder'

export interface HomeTree {
  chats: Chat[]
  folders: Folder[]
}

const EMPTY_CHATS: Chat[] = []
const EMPTY_FOLDERS: Folder[] = []
export const EMPTY_HOME_TREE: HomeTree = { chats: EMPTY_CHATS, folders: EMPTY_FOLDERS }
