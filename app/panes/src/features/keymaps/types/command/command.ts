import type { CommandCategory } from '@/features/keymaps/types/command/command-category'

export interface Command {
  id: string
  label: string
  category: CommandCategory
  defaultChord: string
  liveEditable: boolean
}
