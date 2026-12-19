import { useState, type KeyboardEvent } from 'react'
<<<<<<< HEAD:app/panes/src/features/agent/chat/use-chat-input.ts
import { OFFLINE_SEND_REASON } from '@/features/agent/composer/draft/composer-state'
import type { PickerItem } from '@/features/agent/composer/draft/stash/picker-item'
import type { CaretEdges } from '@/features/agent/composer/plate/move/caret-edges'
import type { ComposerShape } from '@/features/agent/composer/plate/shape/composer-shape'
import { chatPromptToSend } from '@/features/agent/composer/plate/shape/chat-prompt-send'
import { SendMemo } from '@/features/agent/composer/plate/shape/send-memo'
import { useChatPlace } from '@/features/tabs/hooks/header/use-chat-thread-header-model'
import { handleComposerKey } from '@/features/agent/chat/key/composer-keys'
import type { AgentChatViewProps } from '@/features/agent/chat/view/agent-chat-view-props'
import { usePromptTakeBack } from '@/features/agent/chat/composer/use-prompt-take-back'
import type { ChatComposer } from '@/features/agent/chat/composer/chat-composer'
import type { ChatDraft } from '@/features/agent/chat/draft/chat-draft'
import type { ChatState } from '@/features/agent/chat/state/chat-state'
=======
import { OFFLINE_SEND_REASON } from '@/features/agent/composer/draft/composer-state'
import type { PickerItem } from '@/features/agent/composer/draft/stash/picker-item'
import type { CaretEdges } from '@/features/agent/composer/plate/move/caret-edges'
import type { ComposerShape } from '@/features/agent/composer/plate/shape/composer-shape'
import { chatPromptToSend } from '@/features/agent/composer/plate/shape/chat-prompt-send'
import { SendMemo } from '@/features/agent/composer/plate/shape/send-memo'
import { useChatPlace } from '@/features/tabs/hooks/header/use-chat-thread-header-model'
import { handleComposerKey } from '@/features/agent/chat/key/composer-keys'
import type { AgentChatViewProps } from '@/features/agent/chat/view/agent-chat-view-props'
import { usePromptTakeBack } from '@/features/agent/chat/composer/use-prompt-take-back'
import type { ChatComposer } from '@/features/agent/chat/composer/chat-composer'
import type { ChatDraft } from '@/features/agent/chat/draft/chat-draft'
import type { ChatState } from '@/features/agent/chat/state/chat-state'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/chat/draft/use-chat-input.ts

export function missingAgentNote(props: AgentChatViewProps) {
  const { selectionKnown = true, provider, providers } = props
  if (!selectionKnown || provider) return undefined
  if (providers.some((candidate) => candidate.connected && candidate.enabled))
    return 'This chat has no agent yet. Pick one, then send a message to start it.'
  return 'No agent is installed. Add one in Settings → Agents to start this chat.'
}

interface SendingDeps {
  noteArrival: () => void
  memo: SendMemo
}

function enqueueDraft(
  props: AgentChatViewProps,
  draft: ChatDraft,
  sending: SendingDeps,
  text?: string,
) {
  const { composer, prompts, history } = draft
  const { provider, providerId, selectionKnown = true, model, effort, offline } = props
  const blocked = missingAgentNote(props) ?? (offline ? OFFLINE_SEND_REASON : undefined)
  if (blocked) return composer.setError(blocked)
  const result = prompts.send({
    text: chatPromptToSend(sending.memo, text ?? composer.read()),
    provider: provider === providerId ? '' : provider,
    model: selectionKnown ? model : undefined,
    effort: selectionKnown ? effort : undefined,
  })
  if (!result.ok) return composer.setError(result.error ?? '')
  sending.noteArrival()
  composer.clear()
  composer.setError('')
  composer.slash.reset()
  history.reset()
}

function keyHandler(props: AgentChatViewProps, state: ChatState, parts: InputParts) {
  const { composer, history } = state.draft
  const bindings = {
    slash: parts.picker,
    history,
    canStop: state.feed.facts.working && props.live,
    stop: parts.stop,
    retract: parts.retract,
    stashOrRestore: composer.stashOrRestore,
    selectSlashItem: parts.selectSlashItem,
    send: parts.send,
    enterSends: !state.blank.blank,
    recall: composer.load,
  }
  return (
    event: KeyboardEvent<HTMLDivElement>,
    readMarkdown: () => string,
    caret: CaretEdges,
    shape: ComposerShape,
  ) => handleComposerKey({ targets: bindings, event, readMarkdown, caret, shape })
}

export function useChatInput(props: AgentChatViewProps, state: ChatState) {
  const { wsId, chatId, live } = props
  const { composer, prompts } = state.draft
  const working = state.feed.facts.working
  const scope = useChatPlace(chatId).route?.name
  const [memo] = useState(() => new SendMemo())
  const send = (text?: string) =>
    enqueueDraft(props, state.draft, { noteArrival: state.blank.noteArrival, memo }, text)
  const { stop, retract } = usePromptTakeBack({
    wsId,
    chatId,
    working,
    putBackInComposer: composer.putBack,
    withdraw: prompts.withdraw,
    retract: prompts.retract,
  })
  const { mention, slash } = composer
  const picker = mention.open ? mention : slash
  const selectSlashItem = (item: PickerItem) =>
    mention.open
      ? composer.completeMention(mention.accept(item))
      : composer.completeCommand(slash.accept(item))
  const parts = { picker, stop, retract, selectSlashItem, send }
  return {
    ...parts,
    scope,
    pickerOpen: mention.open || slash.open,
    canStop: working ? live : prompts.sending,
    handleKeyDown: keyHandler(props, state, parts),
  }
}

interface InputParts {
  picker: ChatComposer['mention'] | ChatComposer['slash']
  stop: () => void
  retract: () => boolean
  selectSlashItem: (item: PickerItem) => void
  send: (text?: string) => void
}
