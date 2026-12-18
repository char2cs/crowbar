import { SettingSelect } from '@/features/settings/components/row/setting-select'
import { useSettingField } from '@/features/settings/hooks/field/use-setting-field'
import type { Settings } from '@/features/settings/types/state/settings'
import { SettingRow } from '@/features/settings/components/row/setting-row'

const RENDER_WHITESPACE_OPTIONS = [
  { value: 'none', label: 'None' },
  { value: 'boundary', label: 'Boundary' },
  { value: 'trailing', label: 'Trailing' },
  { value: 'all', label: 'All' },
]

export function RenderWhitespaceSettingRow() {
  const field = useSettingField('renderWhitespace')
  const select = (value: string | null) => {
    if (value) field.set(value as Settings['renderWhitespace'])
  }
  return (
    <SettingRow
      label="Render Whitespace"
      description="Show visible markers for spaces and tabs"
      onReset={field.reset}
      canReset={field.canReset}
    >
      <SettingSelect
        options={RENDER_WHITESPACE_OPTIONS}
        value={field.value}
        onValueChange={select}
      />
    </SettingRow>
  )
}
