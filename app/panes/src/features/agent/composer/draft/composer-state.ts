import { TERMINAL_WAIT_TRUST } from '@/features/agent/api/chat/agent-chat-reads'
import type { AgentTerminalWait } from '@/features/agent/api/prompt/agent-terminal-wait'
import type { ComposerInputs } from '@/features/agent/composer/draft/composer-inputs'
import type { SignpostReason } from '@/features/agent/composer/signpost/signpost-reason'
import type { AskItem } from '@/features/agent/stores/item/work/ask-item'

const COMPOSER_KIND = {
  input: 'input',
  offline: 'offline',
  choices: 'choices',
  compacting: 'compacting',
  signpost: 'signpost',
} as const

export type ComposerState =
  | { kind: typeof COMPOSER_KIND.input }
  | { kind: typeof COMPOSER_KIND.offline }
  | { kind: typeof COMPOSER_KIND.choices; asks: AskItem[] }
  | { kind: typeof COMPOSER_KIND.compacting }
  | { kind: typeof COMPOSER_KIND.signpost; reason: SignpostReason; message: string }

export const OFFLINE_SEND_REASON = 'You are offline. Your draft is kept; reconnect to send it.'

function describeTerminalWait(wait: AgentTerminalWait): string {
  if (wait.kind === TERMINAL_WAIT_TRUST)
    return 'This provider is waiting for you to trust the workspace'
  return 'This provider is waiting for an answer only its terminal can give'
}

function signpost(reason: SignpostReason, message: string): ComposerState {
  return { kind: COMPOSER_KIND.signpost, reason, message }
}

export function resolveComposerState(inputs: ComposerInputs): ComposerState {
  const { live, submitUnavailable, terminalWait, compacting, asks } = inputs

  if (inputs.offline) return { kind: COMPOSER_KIND.offline }
  if (inputs.feedError) return signpost('unfollowed', inputs.feedError)
  if (!live) return signpost('dormant', 'Loading this chat…')
  if (submitUnavailable)
    return signpost('unsupported', 'This provider cannot accept a prompt typed here.')
  if (terminalWait) return signpost('terminal_wait', describeTerminalWait(terminalWait))

  if (asks.length > 0) return { kind: COMPOSER_KIND.choices, asks }

  if (compacting) return { kind: COMPOSER_KIND.compacting }
  return { kind: COMPOSER_KIND.input }
}

export function acceptsTyping(state: ComposerState): boolean {
  const { kind } = state
  return (
    kind === COMPOSER_KIND.input ||
    kind === COMPOSER_KIND.compacting ||
    kind === COMPOSER_KIND.offline
  )
}
