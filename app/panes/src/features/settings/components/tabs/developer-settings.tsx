import { BackupRestoreSection } from '@/features/settings/components/tabs/backup-restore-section'
import { BuildBadgeSection } from '@/features/settings/components/tabs/build-badge-section'
import { ChatSplitViewSetting } from '@/features/settings/components/tabs/chat-split-view-setting'
import { DiagnosticsSection } from '@/features/settings/components/tabs/diagnostics-section'
import { isDesktopApp } from '@/lib/native/tauri-runtime'

export function DeveloperSettings() {
  return (
    <div className="space-y-4">
      <BuildBadgeSection />
      <ChatSplitViewSetting />
      {isDesktopApp() && <DiagnosticsSection />}
      <BackupRestoreSection />
    </div>
  )
}
