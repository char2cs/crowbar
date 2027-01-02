import { DockDissolve } from '@/features/agent/chat/dock/dock-dissolve'
import { ChatDock } from '@/features/agent/chat/dock/chat-dock'
import { ChatWorkingLine } from '@/features/agent/chat/dock/chat-working-line'
import { AgentTranscript } from '@/features/agent/transcript/agent-transcript'
import { setScrollPosition } from '@/features/agent/stores/chat-store'
import { composerProps, footerProps } from '@/features/agent/chat/send/chat-composer-props'
import { SlashPickerView } from '@/features/agent/chat/picker/slash-picker-view'
import { StashPickerView } from '@/features/agent/chat/picker/stash-picker-view'
import type { PartProps } from '@/features/agent/chat/picker/part-props'
import { unsentFilesNote } from '@/features/agent/chat/send/unsent-files'
import { DraftAttachments } from '@/features/agent/composer/attach/staged/draft-attachments'
import { dropDraftFiles } from '@/features/agent/composer/draft/persist/draft-file'
import { missingAgentNote } from '@/features/agent/chat/input/use-chat-input'
import { AgentTerminalFoot } from '@/features/agent/terminal/agent-terminal-foot'

type PartsRead = Omit<PartProps, 'input'>

function ChatTranscript({ props, state }: PartsRead) {
  const { chatId, providers, active, visible, onOpenTerminal } = props
  const { dock } = state.blank
  return (
    <AgentTranscript
      chatId={chatId}
      providers={providers}
      status={state.feed.facts.status}
      working={state.feed.facts.working}
      tail={<ChatWorkingLine chatId={chatId} connecting={props.connecting} />}
      onOpenTerminal={onOpenTerminal}
      promptActions={state.actions.rowActions}
      dockHeight={dock.dockHeight}
      visible={visible && active}
      initialScrollPosition={state.feed.initialScrollPosition}
      onScrollPositionChange={(position) => setScrollPosition(chatId, position)}
      headerClearancePx={props.transcriptHeaderClearancePx ?? 0}
    />
  )
}

function dockNote({ props, state }: PartsRead) {
  const { handingOver, unsentFiles } = state.feed
  const waiting = handingOver ? undefined : unsentFilesNote(unsentFiles)
  return waiting ?? (props.providerId ? undefined : missingAgentNote(props))
}

function waitingFiles({ props, state }: PartsRead) {
  const { handingOver, unsentFiles } = state.feed
  if (handingOver) return undefined
  return (
    <DraftAttachments
      files={unsentFiles ?? []}
      note="Waiting"
      onRemove={(_, file) => void dropDraftFiles(props.chatId, [file])}
    />
  )
}

function DockPart({ props, state, input, surface }: PartProps & { surface: HTMLElement | null }) {
  return (
    <ChatDock
      wsId={props.wsId}
      chatId={props.chatId}
      blank={state.blank.blank}
      dockRef={state.blank.dock.dockRef}
      plan={state.feed.facts.plan}
      providers={props.providers}
      failureActions={state.actions.rowActions}
      onStopShell={state.actions.onStopShell}
      onEditPrompt={state.draft.editPrompt}
      pickers={
        <>
          <StashPickerView composer={state.draft.composer} />
          <SlashPickerView composer={state.draft.composer} input={input} />
        </>
      }
      note={dockNote({ props, state })}
      waiting={waitingFiles({ props, state })}
      error={state.draft.composer.error}
      composer={{ ...composerProps(props, state, input), surface }}
      footer={props.terminalFoot ? undefined : footerProps(props, state, input.scope)}
    />
  )
}

export function ChatBody({
  props,
  state,
  input,
  surface,
}: PartProps & { surface: HTMLElement | null }) {
  const { blank, settling } = state.blank
  const { composer } = state.draft
  return (
    <>
      {!blank && <ChatTranscript props={props} state={state} />}
      {!blank && !settling && <DockDissolve />}
      {blank && composer.stashPickerOpen && (
        <div className="blank-picker">
          <StashPickerView composer={composer} />
        </div>
      )}
      {blank && input.pickerOpen && (
        <div className="blank-picker">
          <SlashPickerView composer={composer} input={input} />
        </div>
      )}
      {!settling && <DockPart props={props} state={state} input={input} surface={surface} />}
      {props.terminalFoot && (
        <AgentTerminalFoot
          chatId={props.chatId}
          slot={props.terminalFoot}
          footer={footerProps(props, state, input.scope)}
        />
      )}
    </>
  )
}
