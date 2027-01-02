import { useRef } from 'react'
import { DndScope } from '@/features/agent/chat/dock/dnd-scope'
import { DockStack } from '@/features/agent/chat/dock/dock-stack'
import { AgentComposer } from '@/features/agent/composer/agent-composer'
import type { ChatMarkdownEditorHandle } from '@/features/agent/composer/plate/editor/chat-markdown-editor-handle'
import { ViewSwitch } from '@/features/agent/controls/view-switch'
import { columnClassName } from '@/features/agent/pane/state/column-class-name'
import { CHAT_VIEW } from '@/features/agent/pane/state/pane-views'
import { useZoomStore } from '@/features/window/stores/viewport/zoom-store'

const nothing = () => {}

const CHAT_ONLY = { presentation: CHAT_VIEW, splitting: false } as const

function WaitingBox() {
  const editorRef = useRef<ChatMarkdownEditorHandle>(null)
  return (
    <AgentComposer
      wsId=""
      chatId=""
      placement="dock"
      focused={false}
      greeting=""
      editorRef={editorRef}
      asks={[]}
      providerLabel=""
      live
      offline={false}
      working={false}
      takesMidTurn={false}
      compacting={false}
      sending={false}
      submitUnavailable={false}
      canStop={false}
      slashOpen={false}
      onShapeChange={nothing}
      onKeyDown={nothing}
      onSend={nothing}
      onStop={nothing}
      onMentionThread={nothing}
      onOpenTerminal={nothing}
    />
  )
}

function WaitingBar() {
  return (
    <div className="underbar" data-touch>
      <div className="left" />
      <span className="place">{'\u00a0'}</span>
      <div className="mid">
        <ViewSwitch presentation={CHAT_VIEW} onSelect={nothing} />
      </div>
      <div className="right" />
    </div>
  )
}

export function WaitingChat() {
  const zoom = useZoomStore.use.zoom()
  return (
    <div inert className="chat-pane-host relative flex h-full min-h-0 w-full flex-col">
      <div data-slot="chat-column" data-touch className={columnClassName(CHAT_ONLY)}>
        <div className="relative min-h-0 flex-1">
          <div className="h-full" style={{ zoom }}>
            <DndScope>
              <section className="agent-chat chat" aria-label="Agent chat">
                <DockStack
                  blank={false}
                  dockRef={null}
                  pill={<WaitingBox />}
                  footer={<WaitingBar />}
                />
              </section>
            </DndScope>
          </div>
        </div>
      </div>
    </div>
  )
}
