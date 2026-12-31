import { EditorHostRegistry } from '@/features/panes/components/editor/editor-host-registry'
import { ChatStage } from '@/features/panes/components/content/chat-stage'
import { SplitViewRoot } from '@/features/panes/components/split/split-view-root'
import { useCoarsePointer } from '@/lib/interaction/coarse-pointer'

export function WorkspaceLayoutRoot() {
  const coarse = useCoarsePointer()
  return (
    <div className="min-h-0 flex-1">
      {coarse ? <ChatStage /> : <SplitViewRoot />}
      <EditorHostRegistry />
    </div>
  )
}
