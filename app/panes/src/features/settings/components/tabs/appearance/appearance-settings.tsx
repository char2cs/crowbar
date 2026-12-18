import { iconThemeRegistry } from '@/extensions/icon-themes/icon-theme-registry'
import { themeRegistry } from '@/extensions/themes/theme-registry'
import Section from '@/features/settings/components/row/settings-section'
import { FontSelectorSettingRow } from '@/features/settings/components/tabs/appearance/font-selector-setting-row'
import { SelectSettingRow } from '@/features/settings/components/tabs/control/select-setting-row'
import { SwitchSettingRow } from '@/features/settings/components/tabs/control/switch-setting-row'
import { ThemeSelectSettingRow } from '@/features/settings/components/tabs/appearance/theme-select-setting-row'
import { UiFontSizeRow } from '@/features/settings/components/tabs/appearance/ui-font-size-row'

const THEME_MODE_OPTIONS = [
  { value: 'system', label: 'Sync with System' },
  { value: 'light', label: 'Light' },
  { value: 'dark', label: 'Dark' },
]

const TAB_LIST_SCOPE_OPTIONS = [
  { value: 'project', label: 'Current project' },
  { value: 'all', label: 'Everything on this client' },
]

const SIDEBAR_POSITION_OPTIONS = [
  { value: 'left', label: 'Left' },
  { value: 'right', label: 'Right' },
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
    <SelectSettingRow
      setting="sidebarPosition"
      label="Sidebar Position"
      description="Which side the file sidebar appears on"
      options={SIDEBAR_POSITION_OPTIONS}
      width="compact"
    />
    <SelectSettingRow
      setting="tabListScope"
      label="Tab list"
      description="Which tabs the strip lists: those of the current project, or every tab open on this client across all projects and hosts"
      options={TAB_LIST_SCOPE_OPTIONS}
      width="compact"
    />
    <SwitchSettingRow
      setting="sidebarFollowsFocus"
      label="Sidebar follows focus"
      description="Switch the sidebar between Chats, Files and Git as focus moves between chats, editors and diffs."
    />
    <SwitchSettingRow
      setting="buildReadout"
      label="Build readout"
      description="Show the build, daemon connection, frame rate and open terminal, agent and workspace counts at the foot of the sidebar, or in the tab strip while it is hidden"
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
