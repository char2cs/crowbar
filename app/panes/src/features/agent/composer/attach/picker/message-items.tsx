import {
  ArrowCounterClockwiseIcon,
  AtIcon,
  ChatsCircleIcon,
  TerminalWindowIcon,
} from '@phosphor-icons/react'
import type { PlusItem } from '@/features/agent/composer/attach/picker/plus-item'

export const ITEM_ICON_PX = 16

interface MessageActions {
  onMentionFile: () => void
  onMentionThread: () => void
  onStartCommand?: () => void
  onRestoreStash?: () => void
}

function stashItems({ onRestoreStash }: MessageActions): PlusItem[] {
  if (!onRestoreStash) return []
  return [
    {
      id: 'restore-stash',
      label: 'Restore stash…',
      icon: <ArrowCounterClockwiseIcon size={ITEM_ICON_PX} />,
      glyph: 'ArrowClockwise',
      divider: true,
      takesKeyboard: true,
      run: onRestoreStash,
    },
  ]
}

function commandItems({ onStartCommand }: MessageActions): PlusItem[] {
  if (!onStartCommand) return []
  return [
    {
      id: 'command',
      label: 'Run a command',
      icon: <TerminalWindowIcon size={ITEM_ICON_PX} />,
      glyph: 'TerminalWindow',
      hint: '/',
      takesKeyboard: true,
      run: onStartCommand,
    },
  ]
}

export function messageItems(actions: MessageActions, declared: PlusItem[]): PlusItem[] {
  return [
    {
      id: 'mention',
      label: 'Mention a file',
      icon: <AtIcon size={ITEM_ICON_PX} />,
      glyph: 'At',
      hint: '@',
      divider: true,
      takesKeyboard: true,
      run: actions.onMentionFile,
    },
    ...commandItems(actions),
    {
      id: 'thread',
      label: 'Another thread',
      icon: <ChatsCircleIcon size={ITEM_ICON_PX} />,
      glyph: 'ChatsCircle',
      takesKeyboard: true,
      run: actions.onMentionThread,
    },
    ...stashItems(actions),
    ...declared.map((item, index) => ({ ...item, divider: index === 0 })),
  ]
}
