import type { ReactNode } from 'react'
import type { useThreadLifecycle } from '@/features/agent/pane/frame/use-thread-lifecycle'
import { AgentTerminalWaitBanner } from '@/features/agent/terminal/agent-terminal-wait-banner'
import type { AgentChatPaneBodyProps } from '@/features/agent/pane/agent-chat-pane-body-props'
import type { PaneActions } from '@/features/agent/pane/state/pane-actions'
import type { PaneState } from '@/features/agent/pane/state/pane-state'
import { ComposerSignpost } from '@/features/agent/composer/signpost/composer-signpost'
import { ThreadSignpost } from '@/features/agent/composer/signpost/thread-signpost'
import { useAnswerTerminalWait } from '@/features/agent/hooks/use-answer-terminal-wait'

export function usePaneSignpost(
  props: AgentChatPaneBodyProps,
  state: PaneState,
  actions: PaneActions,
  thread: ReturnType<typeof useThreadLifecycle>,
): ReactNode | undefined {
  const answerTerminalWait = useAnswerTerminalWait(props.wsId, state.shownChatId)
  const { revival } = state.attach
  if (thread) {
    return (
      <div data-testid="agent-thread-banner">
        <ThreadSignpost lifecycle={thread} />
      </div>
    )
  }
  if (state.waitingBannerShown) {
    const label = state.providers.find((p) => p.id === state.fields.activeProviderId)?.displayName
    return (
      <AgentTerminalWaitBanner
        kind={state.fields.waitKind ?? ''}
        providerLabel={label ?? ''}
        onOpenTerminal={actions.escort.openTerminalFromBanner}
        answers={state.fields.waitAnswers}
        onAnswer={answerTerminalWait}
      />
    )
  }
  if (!state.revivingBannerShown || !revival) return undefined
  return (
    <div data-testid="agent-reviving-banner">
      <ComposerSignpost reason="reviving" message={revival.message} onOpenTerminal={() => {}} />
    </div>
  )
}
