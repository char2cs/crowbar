import { EditorHostRegistry } from '@/features/panes/components/editor/editor-host-registry'
import { ChatStage } from '@/features/panes/components/content/chat-stage'
import { SplitViewRoot } from '@/features/panes/components/split/split-view-root'
import { isPhone } from '@/lib/shell/platform'

export function WorkspaceLayoutRoot() {
  return (
    <div className="min-h-0 flex-1">
      {isPhone() ? <ChatStage /> : <SplitViewRoot />}
      <EditorHostRegistry />
    </div>
  )
}
