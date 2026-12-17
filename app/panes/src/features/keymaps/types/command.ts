import type { CommandCategory } from '@/features/keymaps/types/command-category'

export interface Command {
  id: string
  label: string
  category: CommandCategory
  defaultChord: string
  liveEditable: boolean
}
