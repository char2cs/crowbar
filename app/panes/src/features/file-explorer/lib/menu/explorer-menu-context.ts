import type { useFileClipboardStore } from '@/features/file-explorer/stores/file-explorer-clipboard-store'
import type { ExplorerMenuOptions } from './explorer-menu-options'
import type { FileFeedbackKind } from '../file-feedback-kind'

type ClipboardActions = ReturnType<typeof useFileClipboardStore.getState>['actions']

export interface ExplorerMenuContext extends ExplorerMenuOptions {
  path: string
  isDir: boolean
  clipboardActions: ClipboardActions
  flashFeedback(path: string, kind: FileFeedbackKind): void
  createEnvTemplateFile(sourcePath: string, targetFileName: string): Promise<void>
  showProperties(path: string): void
}
