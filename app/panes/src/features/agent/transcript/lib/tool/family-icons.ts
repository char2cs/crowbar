import {
  FetchIcon,
  FileIcon,
  PencilIcon,
  SearchIcon,
  SubagentIcon,
  TerminalIcon,
  ToolIcon,
} from '@/features/agent/shared/agent-icons'
import type { ToolFamily } from '@/features/agent/transcript/lib/tool/tool-family'

export const OTHER_ICON = ToolIcon

export const FAMILY_ICONS: Partial<Record<ToolFamily, typeof ToolIcon>> = {
  read: FileIcon,
  edit: PencilIcon,
  execute: TerminalIcon,
  search: SearchIcon,
  fetch: FetchIcon,
  subagent: SubagentIcon,
}
