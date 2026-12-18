import Section from '@/features/settings/components/row/settings-section'
import { SwitchSettingRow } from '@/features/settings/components/tabs/control/switch-setting-row'

export function ChatSplitViewSetting() {
  return (
    <Section
      title="Agent chats"
      description="Diagnostics for the chat surface itself. Persisted across restarts."
    >
      <SwitchSettingRow
        setting="chatSplitPresentationEnabled"
        label="Split view"
        description="Add a third surface to every chat's switcher, showing the reconstructed chat and its live terminal side by side — for spotting where the two disagree. Both surfaces render at once, so leave it off unless you are looking at something."
        testId="chat-split-view-toggle"
      />
    </Section>
  )
}
