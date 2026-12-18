import Section from '@/features/settings/components/row/settings-section'
import { NumberSettingRow } from '@/features/settings/components/tabs/control/number-setting-row'
import { SelectSettingRow } from '@/features/settings/components/tabs/control/select-setting-row'
import { SwitchSettingRow } from '@/features/settings/components/tabs/control/switch-setting-row'
import { TerminalFontFamilyRow } from '@/features/settings/components/tabs/terminal/terminal-font-family-row'

const NUMBER_WIDTH = 'number'
const FRACTIONAL_STEP = 0.1
const SCROLLBACK_STEP = 1000

const CURSOR_STYLE_OPTIONS = [
  { value: 'block', label: 'Block' },
  { value: 'underline', label: 'Underline' },
  { value: 'bar', label: 'Bar' },
]

const TypographySection = () => (
  <Section title="Typography">
    <TerminalFontFamilyRow />
    <NumberSettingRow
      setting="terminalFontSize"
      label="Font Size"
      description="Terminal font size in pixels"
      min="8"
      max="32"
      width={NUMBER_WIDTH}
    />
    <NumberSettingRow
      setting="terminalLineHeight"
      label="Line Height"
      description="Line height multiplier"
      min="1"
      max="2"
      step={FRACTIONAL_STEP}
      width={NUMBER_WIDTH}
    />
    <NumberSettingRow
      setting="terminalLetterSpacing"
      label="Letter Spacing"
      description="Additional spacing between characters"
      min="-5"
      max="5"
      step={FRACTIONAL_STEP}
      width={NUMBER_WIDTH}
    />
    <NumberSettingRow
      setting="terminalScrollback"
      label="Scrollback"
      description="How many lines of terminal history to keep in memory"
      min="1000"
      max="100000"
      step={SCROLLBACK_STEP}
      width="default"
    />
  </Section>
)

const CursorSection = () => (
  <Section title="Cursor">
    <SelectSettingRow
      setting="terminalCursorStyle"
      label="Cursor Style"
      description="Shape of the cursor"
      options={CURSOR_STYLE_OPTIONS}
    />
    <SwitchSettingRow
      setting="terminalCursorBlink"
      label="Blinking Cursor"
      description="Whether the cursor should blink"
    />
    <NumberSettingRow
      setting="terminalCursorWidth"
      label="Cursor Width"
      description="Thickness of the bar or block cursor"
      min="1"
      max="6"
      width={NUMBER_WIDTH}
    />
  </Section>
)

export const TerminalSettings = () => (
  <div className="space-y-4">
    <TypographySection />
    <CursorSection />
  </div>
)
