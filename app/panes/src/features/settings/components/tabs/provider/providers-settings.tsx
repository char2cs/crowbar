<<<<<<< HEAD:app/panes/src/features/settings/components/tabs/provider/providers-settings.tsx
import { DescriptorStatus } from '@/features/agent/components/frame/descriptor-status'
import { ChatPresentationSetting } from '@/features/settings/components/tabs/chat/chat-presentation-setting'
import { DefaultPermissionLevelSetting } from '@/features/settings/components/tabs/chat/default-permission-level-setting'
import { DescriptorUpload } from '@/features/settings/components/tabs/developer/descriptor-upload'
import { ProvidersSettingsView } from '@/features/settings/components/tabs/provider/providers-settings-view'
import { useDescriptorUpload } from '@/features/settings/hooks/device/use-descriptor-upload'
import { useProvidersSettings } from '@/features/settings/hooks/provider/use-providers-settings'
=======
import { DescriptorStatus } from '@/features/agent/components/frame/descriptor-status'
import { ChatPresentationSetting } from '@/features/settings/components/tabs/chat/chat-presentation-setting'
import { DefaultPermissionLevelSetting } from '@/features/settings/components/tabs/chat/default-permission-level-setting'
import { DescriptorUpload } from '@/features/settings/components/tabs/developer/descriptor-upload'
import { ProvidersSettingsView } from '@/features/settings/components/tabs/provider/providers-settings-view'
import { useDescriptorUpload } from '@/features/settings/hooks/device/use-descriptor-upload'
import { useProvidersSettings } from '@/features/settings/hooks/provider/use-providers-settings'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/settings/components/tabs/providers-settings.tsx

export const ProvidersSettings = () => {
  const { providers, status, retry, toggle, toggleTools, reorder } = useProvidersSettings()
  const { uploading, descriptorRefresh, upload } = useDescriptorUpload()

  return (
    <div className="space-y-4">
      <ProvidersSettingsView
        providers={providers}
        status={status}
        onToggle={toggle}
        onToggleTools={toggleTools}
        onReorder={reorder}
        onRetry={retry}
        permission={<DefaultPermissionLevelSetting />}
        descriptor={
          <DescriptorUpload uploading={uploading} onUpload={(file) => void upload(file)} />
        }
        footer={<DescriptorStatus key={descriptorRefresh} />}
      />
      <ChatPresentationSetting />
    </div>
  )
}
