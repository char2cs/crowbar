import { EditorHostRegistry } from '@/features/panes/components/editor/editor-host-registry'
import { MobileChatStage } from '@/features/panes/components/content/mobile-chat-stage'
import { SplitViewRoot } from '@/features/panes/components/split/split-view-root'
import { IS_MOBILE } from '@/lib/bridge/platform'

export function WorkspaceLayoutRoot() {
  return (
    <div className="min-h-0 flex-1">
      {IS_MOBILE ? <MobileChatStage /> : <SplitViewRoot />}
      <EditorHostRegistry />
    </div>
  )
}
