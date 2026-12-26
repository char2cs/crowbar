import { createElement } from 'react'
import type { PaneContent } from '@/features/panes/types/content/pane-content'

interface ProbeProps {
  isOpen?: boolean
  buffer?: PaneContent | null
  onCloseTab?: (id: string) => void
  onCloseOthers?: (id: string) => void
  onCloseAll?: () => void
  onCloseToRight?: (id: string) => void
  onRevealInFinder?: (path: string) => void
}

export const menuProbe: { onRevealInFinder: undefined | ((path: string) => void) } = {
  onRevealInFinder: undefined,
}

function action(label: string, run: () => void) {
  return createElement('button', { key: label, onClick: run }, label)
}

export function TabContextMenuProbe(props: ProbeProps) {
  menuProbe.onRevealInFinder = props.onRevealInFinder
  const { isOpen, buffer } = props
  if (!isOpen || !buffer) return null
  return createElement(
    'div',
    { 'data-testid': 'ctx-menu', 'data-buffer-id': buffer.id },
    action('close', () => props.onCloseTab?.(buffer.id)),
    action('close-others', () => props.onCloseOthers?.(buffer.id)),
    action('close-all', () => props.onCloseAll?.()),
    action('close-to-right', () => props.onCloseToRight?.(buffer.id)),
  )
}
