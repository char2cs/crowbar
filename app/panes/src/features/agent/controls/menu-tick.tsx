import { CheckIcon } from '@/features/agent/agent-icons'

const CHECK_PX = 12

export const MENU_ITEM_CLASS =
  'ui-font ui-text-sm flex pointer-coarse:min-h-11 w-full items-center gap-2 rounded-lg px-2.5 py-1.5 text-left text-foreground'

export function MenuTick({ shown }: { shown: boolean }) {
  if (shown) return <CheckIcon size={CHECK_PX} className="shrink-0" />
  return <span className="inline-block size-3 shrink-0" />
}
