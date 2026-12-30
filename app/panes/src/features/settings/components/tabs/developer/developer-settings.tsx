import { BackupRestoreSection } from '@/features/settings/components/tabs/developer/backup-restore-section'
import { BuildBadgeSection } from '@/features/settings/components/tabs/developer/build-badge-section'
import { ChatSplitViewSetting } from '@/features/settings/components/tabs/chat/chat-split-view-setting'

export function DeveloperSettings() {
  return (
    <div className="space-y-4">
      <BuildBadgeSection />
      <ChatSplitViewSetting />
      <BackupRestoreSection />
    </div>
  )
}
