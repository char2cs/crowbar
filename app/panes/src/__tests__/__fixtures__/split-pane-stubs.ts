import { createElement, type ReactNode } from 'react'

export const handed = new Set<unknown>()

interface ChatViewStubProps {
  active: boolean
  visible: boolean
  presentation: 'chat' | 'terminal' | 'split'
  splitEnabled: boolean
  onSelectPresentation: (next: 'chat' | 'terminal' | 'split') => void
  onOpenTerminal: () => void
  blankSignpost?: ReactNode
}

interface XtermStubProps {
  sessionId: string
  isActive: boolean
  isVisible?: boolean
}

export async function chatViewModule() {
  const { ViewSwitch } = await import('@/features/agent/controls/view/view-switch')
  const AgentChatView = (props: ChatViewStubProps) => {
    handed.add(props.onOpenTerminal).add(props.onSelectPresentation)
    const attrs = {
      'data-testid': 'chat-view',
      'data-active': String(props.active),
      'data-visible': String(props.visible),
    }
    const switcher =
      props.presentation === 'terminal'
        ? null
        : createElement(ViewSwitch, {
            presentation: props.presentation,
            splitEnabled: props.splitEnabled,
            onSelect: props.onSelectPresentation,
          })
    const composer = createElement('textarea', { 'data-testid': 'composer' })
    return createElement('div', attrs, composer, props.blankSignpost, switcher)
  }
  return { AgentChatView }
}

export function xtermStub({ sessionId, isActive, isVisible }: XtermStubProps) {
  const attrs = {
    'data-testid': 'xterm',
    'data-session-id': sessionId,
    'data-active': String(isActive),
    'data-visible': String(isVisible),
  }
  return createElement('div', attrs, createElement('textarea', { 'data-testid': 'tty' }))
}
