import { currentPlatform } from '@/lib/shell/platform'

type Platform = typeof currentPlatform

function groundOf(typeId: string, platform: Platform): string {
  if (platform === 'ios') return 'transparent'
  if (typeId === 'core.editor') return 'var(--background)'
  if (typeId === 'core.console') return 'var(--code)'
  return platform === 'macos' ? 'transparent' : 'var(--pane-chrome-bg)'
}

export function paintPaneSurface(
  body: HTMLElement,
  typeId: string,
  platform: Platform = currentPlatform,
): void {
  body.style.backgroundColor = groundOf(typeId, platform)
}
