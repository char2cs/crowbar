import { useState } from 'react'
import { CHAT_TITLE_TEXT } from '@/components/ui/chat-title-text'
import { performRenameChat } from '@/components/sidebar/lib/row-actions'
import { InlineRenameInput } from '@/components/sidebar/inline-rename-input'
import { useChatBranchHeaderModel } from '@/features/tabs/hooks/use-chat-branch-header-model'
import { ChatBranchHeaderView } from './chat-branch-header-view'

interface ChatBranchHeaderProps {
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

export function ChatBranchHeader({ chatId, className }: ChatBranchHeaderProps) {
  const model = useChatBranchHeaderModel(chatId)
  const [renaming, setRenaming] = useState(false)
  const { title } = model
  const editor =
    renaming && title !== null ? (
      <TitleEditor chatId={chatId} title={title} onDone={() => setRenaming(false)} />
    ) : undefined

  return (
    <ChatBranchHeaderView
      model={model}
      className={className}
      onDoubleClick={() => setRenaming(title !== null)}
      titleSlot={editor}
    />
  )
}
