import { iconThemeRegistry } from '@/extensions/icon-themes/icon-theme-registry'
import { themeRegistry } from '@/extensions/theme-registry'
import Section from '@/features/settings/components/form/settings-section'
import { FontSelectorSettingRow } from '@/features/settings/components/tabs/appearance/font-selector-setting-row'
import { SelectSettingRow } from '@/features/settings/components/tabs/select-setting-row'
import { SwitchSettingRow } from '@/features/settings/components/tabs/switch-setting-row'
import { ThemeSelectSettingRow } from '@/features/settings/components/tabs/appearance/theme-select-setting-row'
import { UiFontSizeRow } from '@/features/settings/components/tabs/appearance/ui-font-size-row'

const THEME_MODE_OPTIONS = [
  { value: 'system', label: 'Sync with System' },
  { value: 'light', label: 'Light' },
  { value: 'dark', label: 'Dark' },
]

const ThemeSection = () => (
  <Section title="Theme">
    <ThemeSelectSettingRow
      setting="theme"
      registry={themeRegistry}
      label="Color Theme"
      description="Choose your active color theme"
    />
    <SelectSettingRow
      setting="themeMode"
      label="Theme Mode"
      description="Use light, dark, or follow system preference"
      options={THEME_MODE_OPTIONS}
      width="wide"
    />
  </Section>
)

const IconsSection = () => (
  <Section title="Icons">
    <ThemeSelectSettingRow
      setting="iconTheme"
      registry={iconThemeRegistry}
      label="Icon Theme"
      description="Icons displayed in the file tree and tabs"
    />
  </Section>
)

const TypographySection = () => (
  <Section title="Typography">
    <FontSelectorSettingRow
      setting="uiFontFamily"
      label="UI Font Family"
      description="Font family for UI elements (file tree, markdown, etc.)"
    />
    <FontSelectorSettingRow
      setting="headingFontFamily"
      label="Heading Font Family"
      description="Font for headings — Markdown titles, dialog titles, settings section titles"
    />
    <UiFontSizeRow />
  </Section>
)

const LayoutSection = () => (
  <Section title="Layout">
    <SwitchSettingRow
      setting="buildReadout"
      label="Build readout"
      description="Show the build, daemon connection, frame rate and open terminal, agent and workspace counts at the foot of the chat list"
    />
  </Section>
)

export const AppearanceSettings = () => (
  <div className="space-y-4">
    <ThemeSection />
    <IconsSection />
    <TypographySection />
    <LayoutSection />
  </div>
)
