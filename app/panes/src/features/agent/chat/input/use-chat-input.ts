import { useState, type KeyboardEvent } from 'react'
import { finishUnsentFiles } from '@/components/layout/draft/draft-thread'
import { goneThreadRefusal } from '@/features/agent/chat/send/gone-thread'
import { unsentFilesRefusal } from '@/features/agent/chat/send/unsent-files'
import type { DraftFile } from '@/features/agent/composer/draft/persist/draft-file'
import { OFFLINE_SEND_REASON } from '@/features/agent/composer/draft/composer-state'
import type { PickerItem } from '@/features/agent/composer/draft/stash/picker-item'
import type { CaretEdges } from '@/features/agent/composer/plate/caret-edges'
import type { ComposerShape } from '@/features/agent/composer/plate/shape/composer-shape'
import { chatPromptToSend } from '@/features/agent/composer/plate/shape/chat-prompt-send'
import { SendMemo } from '@/features/agent/composer/plate/shape/send-memo'
import { useChatPlace } from '@/features/tabs/hooks/use-chat-thread-header-model'
import { handleComposerKey } from '@/features/agent/chat/keyboard/composer-keys'
import type { AgentChatViewProps } from '@/features/agent/chat/view/agent-chat-view-props'
import { usePromptTakeBack } from '@/features/agent/chat/send/use-prompt-take-back'
import type { ChatComposer } from '@/features/agent/chat/send/chat-composer'
import type { ChatDraft } from '@/features/agent/chat/input/chat-draft'
import { answerChoice } from '@/features/agent/api/chat/agent-chat-commands'
import { refusalsOf, takesWordsInstead } from '@/features/agent/composer/choice/ask/refusal'
import type { AskItem } from '@/features/agent/stores/item/work/ask-item'
import { refusal } from '@/features/agent/stores/sending/sending'
import { UNREACHED } from '@/lib/errors/report'
import { actionErrorMessage } from '@/features/hosts/lib/host-failure-notice'
import type { ChatState } from '@/features/agent/chat/chat-state'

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
  unsentFiles: DraftFile[] | undefined
}

function blockOf(props: AgentChatViewProps): string | undefined {
  return missingAgentNote(props) ?? (props.offline ? OFFLINE_SEND_REASON : undefined)
}

function canSend(props: AgentChatViewProps, words: string, files?: DraftFile[]): boolean {
  const isBlocked = props.threadBlocked || blockOf(props) !== undefined || !!files?.length
  return !isBlocked && refusal(words) === null
}

function enqueueDraft(
  props: AgentChatViewProps,
  draft: ChatDraft,
  sending: SendingDeps,
  text?: string,
) {
  const { composer, prompts, history } = draft
  const { provider, providerId, selectionKnown = true, model, effort } = props
  if (props.threadBlocked) return
  const blocked = blockOf(props)
  if (blocked) return composer.setError(blocked)
  const gone = goneThreadRefusal(text ?? composer.read(), props.wsId)
  if (gone) return composer.setError(gone)
  const waiting = unsentFilesRefusal(sending.unsentFiles)
  if (waiting) {
    composer.setError(waiting)
    return void finishUnsentFiles(props.chatId)
  }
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

async function refuseAsks({ wsId, chatId }: AgentChatViewProps, asks: AskItem[]): Promise<void> {
  await Promise.all(
    asks.map((ask) => answerChoice(wsId, chatId, ask.choice.id, { optionIds: refusalsOf(ask) })),
  )
}

function useSend(
  props: AgentChatViewProps,
  draft: ChatDraft,
  asks: AskItem[],
  sending: SendingDeps,
) {
  const [isRefusing, setRefusing] = useState(false)
  const sendInstead = (text?: string) => {
    setRefusing(true)
    void refuseAsks(props, asks)
      .then(() => enqueueDraft(props, draft, sending, text))
      .catch((failure: unknown) => draft.composer.setError(actionErrorMessage(failure, UNREACHED)))
      .finally(() => setRefusing(false))
  }
  return (text?: string) => {
    if (isRefusing) return
    const words = chatPromptToSend(sending.memo, text ?? draft.composer.read())
    const isInstead = takesWordsInstead(asks) && canSend(props, words.trim(), sending.unsentFiles)
    if (isInstead) return sendInstead(text)
    enqueueDraft(props, draft, sending, text)
  }
}

function keyHandler(props: AgentChatViewProps, state: ChatState, parts: InputParts) {
  const { composer, history } = state.draft
  const bindings = {
    slash: parts.picker,
    history,
    canStop: state.feed.facts.working && props.live,
    stop: parts.stop,
    retract: parts.retract,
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
  const { unsentFiles, facts } = state.feed
  const { asks } = facts
  const send = useSend(props, state.draft, asks, {
    noteArrival: state.blank.noteArrival,
    memo,
    unsentFiles,
  })
  const { stop, retract, editQueued } = usePromptTakeBack({
    wsId,
    chatId,
    working,
    putBackInComposer: composer.putBack,
    focusComposer: composer.focus,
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
    editQueued,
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
