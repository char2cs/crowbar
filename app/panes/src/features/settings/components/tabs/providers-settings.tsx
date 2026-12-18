import { DescriptorStatus } from '@/features/agent/components/frame/descriptor-status'
import { ChatPresentationSetting } from '@/features/settings/components/tabs/chat-presentation-setting'
import { DefaultPermissionLevelSetting } from '@/features/settings/components/tabs/default-permission-level-setting'
import { DescriptorUpload } from '@/features/settings/components/tabs/descriptor-upload'
import { ProvidersSettingsView } from '@/features/settings/components/tabs/providers-settings-view'
import { useDescriptorUpload } from '@/features/settings/hooks/use-descriptor-upload'
import { useProvidersSettings } from '@/features/settings/hooks/use-providers-settings'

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
