import Section from '@/features/settings/components/row/settings-section'
import { SwitchSettingRow } from '@/features/settings/components/tabs/control/switch-setting-row'

export function ChatPresentationSetting() {
  return (
    <Section title="Chat">
      <SwitchSettingRow
        setting="chatIsDefaultPresentation"
        label="Chat By Default"
        description="Open a chat on Chat rather than Terminal. Both surfaces stay in every chat either way — this only picks the one you land on."
        testId="chat-default-presentation-toggle"
      />
    </Section>
  )
}
