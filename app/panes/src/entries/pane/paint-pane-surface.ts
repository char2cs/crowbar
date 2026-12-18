import { currentPlatform } from '@/lib/bridge/platform'

export function paintPaneSurface(
  body: HTMLElement,
  typeId: string,
  platform: typeof currentPlatform = currentPlatform,
): void {
  const editorView = typeId === 'core.editor'
  const chrome = platform === 'macos' ? 'transparent' : 'var(--pane-chrome-bg)'
  body.style.backgroundColor = editorView ? 'var(--background)' : chrome
}
