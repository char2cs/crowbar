import { NumberSettingRow } from './number-setting-row'
import { SwitchSettingRow } from './switch-setting-row'

export function EditorBehaviourRows() {
  return (
    <>
      <NumberSettingRow
        setting="maxOpenTabs"
        label="Max Open Tabs"
        description="Maximum number of tabs before oldest closes"
        min="1"
        max="100"
      />
      <SwitchSettingRow
        setting="autoSave"
        label="Auto Save"
        description="Automatically save files when editing"
      />
      <SwitchSettingRow
        setting="formatOnSave"
        label="Format on Save"
        description="Format with the language server when saving (manual saves only)"
      />
      <SwitchSettingRow
        setting="inlineBlame"
        label="Inline Blame"
        description="Show who last changed the cursor's line, and when"
      />
      <SwitchSettingRow
        setting="autoCompletion"
        label="Auto Completion"
        description="Show completion suggestions while typing"
      />
      <SwitchSettingRow
        setting="parameterHints"
        label="Parameter Hints"
        description="Show function parameter hints"
      />
    </>
  )
}
