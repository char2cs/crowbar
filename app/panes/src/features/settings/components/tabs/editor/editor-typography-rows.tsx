import { FontFamilySettingRow } from '../appearance/font-family-setting-row'
import { NumberSettingRow } from '../control/number-setting-row'

const LINE_HEIGHT_STEP = 0.1

export function EditorTypographyRows() {
  return (
    <>
      <FontFamilySettingRow />
      <NumberSettingRow
        setting="fontSize"
        label="Font Size"
        description="Editor font size in pixels"
        min="8"
        max="32"
      />
      <NumberSettingRow
        setting="editorLineHeight"
        label="Line Height"
        description="Editor line height multiplier"
        min="1"
        max="2"
        step={LINE_HEIGHT_STEP}
      />
      <NumberSettingRow
        setting="tabSize"
        label="Tab Size"
        description="Number of spaces per tab"
        min="1"
        max="8"
      />
    </>
  )
}
