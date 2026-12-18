import { useState } from 'react'
import { CHAT_TITLE_TEXT } from '@/components/ui/chat/chat-title-text'
import { performRenameChat } from '@/components/sidebar/row/row-actions'
import { InlineRenameInput } from '@/components/sidebar/row/inline-rename-input'
import { useChatThreadHeaderModel } from '@/features/tabs/hooks/header/use-chat-thread-header-model'
import { ChatThreadHeaderView } from './chat-thread-header-view'

interface ChatThreadHeaderProps {
  chatId: string
  wsId: string | null
  className?: string
}

interface TitleEditorProps {
  chatId: string
  title: string
  onDone: () => void
}

function TitleEditor({ chatId, title, onDone }: TitleEditorProps) {
  const confirm = (name: string) => {
    onDone()
    if (name !== title) void performRenameChat(chatId, name)
  }
  return (
    <InlineRenameInput
      defaultValue={title}
      className={CHAT_TITLE_TEXT}
      onConfirm={confirm}
      onCancel={onDone}
    />
  )
}

export function ChatThreadHeader({ chatId, className }: ChatThreadHeaderProps) {
  const model = useChatThreadHeaderModel(chatId)
  const [renaming, setRenaming] = useState(false)
  const { title } = model
  const editor =
    renaming && title !== null ? (
      <TitleEditor chatId={chatId} title={title} onDone={() => setRenaming(false)} />
    ) : undefined

  return (
    <ChatThreadHeaderView
      model={model}
      className={className}
      onDoubleClick={() => setRenaming(title !== null)}
      titleSlot={editor}
    />
  )
}
