import {
  Globe,
  GitPullRequest,
  Package,
  Plus,
  TerminalWindow as Terminal,
} from '@phosphor-icons/react'
import { FileExplorerIcon } from '@/features/file-explorer/components/file-explorer-icon'
import type { PaneContent } from '@/features/panes/types/pane-content'

const MARKETPLACE_PATH = 'extensions://marketplace'
const ICON_TONE = 'text-muted-foreground'
const FILE_ICON_SIZE = 14

export function TabBufferIcon({ buffer }: { buffer: PaneContent }) {
  if (buffer.path === MARKETPLACE_PATH) return <Package className={ICON_TONE} />
  switch (buffer.type) {
    case 'branchReview':
      return <GitPullRequest className={ICON_TONE} />
    case 'terminal':
      return <Terminal className={ICON_TONE} />
    case 'browser':
      return <Globe className={ICON_TONE} />
    case 'newTabPage':
      return <Plus className={ICON_TONE} />
    default:
      return (
        <FileExplorerIcon
          fileName={buffer.name}
          isDir={false}
          className={ICON_TONE}
          size={FILE_ICON_SIZE}
        />
      )
  }
}
