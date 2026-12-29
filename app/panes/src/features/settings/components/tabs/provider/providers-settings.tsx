import { DescriptorStatus } from '@/features/agent/pane/frame/descriptor-status'
import { ChatPresentationSetting } from '@/features/settings/components/tabs/chat/chat-presentation-setting'
import { DefaultPermissionLevelSetting } from '@/features/settings/components/tabs/chat/default-permission-level-setting'
import { DescriptorUpload } from '@/features/settings/components/tabs/developer/descriptor-upload'
import { ProvidersSettingsView } from '@/features/settings/components/tabs/provider/providers-settings-view'
import { useDescriptorRemoval } from '@/features/settings/hooks/device/use-descriptor-removal'
import { useDescriptorUpload } from '@/features/settings/hooks/device/use-descriptor-upload'
import { useProvidersSettings } from '@/features/settings/hooks/provider/use-providers-settings'

export const ProvidersSettings = () => {
  const { providers, status, retry, toggle, toggleTools, reorder } = useProvidersSettings()
  const { uploading, descriptorRefresh, upload, recheckDescriptors } = useDescriptorUpload()
  const { remove } = useDescriptorRemoval({ onRemoved: recheckDescriptors })

  return (
    <div className="space-y-4">
      <ProvidersSettingsView
        providers={providers}
        status={status}
        onToggle={toggle}
        onToggleTools={toggleTools}
        onReorder={reorder}
        onRetry={retry}
        onRemove={(target) => void remove(target)}
        permission={<DefaultPermissionLevelSetting />}
        descriptor={
          <DescriptorUpload uploading={uploading} onUpload={(file) => void upload(file)} />
        }
        footer={
          <DescriptorStatus key={descriptorRefresh} onRemove={(target) => void remove(target)} />
        }
      />
      <ChatPresentationSetting />
    </div>
  )
}
