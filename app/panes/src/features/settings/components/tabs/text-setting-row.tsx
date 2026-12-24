import { Input } from '@/components/ui/input/input'
import { SettingRow } from '@/features/settings/components/form/setting-row'
import { SETTINGS_CONTROL_WIDTHS } from '@/features/settings/components/form/settings-control-widths'
import { useSettingField } from '@/features/settings/hooks/use-setting-field'
import { LITERAL_TEXT } from '@/lib/interaction/literal-text'

type TextSetting = 'browserHomepage' | 'browserCustomSearchUrl'

interface TextSettingRowProps {
  setting: TextSetting
  label: string
  description: string
  placeholder: string
  invalid?: boolean
}

export function TextSettingRow({
  setting,
  label,
  description,
  placeholder,
  invalid,
}: TextSettingRowProps) {
  const field = useSettingField(setting)
  return (
    <SettingRow
      label={label}
      description={description}
      onReset={field.reset}
      canReset={field.canReset}
    >
      <Input
        {...LITERAL_TEXT}
        size="sm"
        placeholder={placeholder}
        value={field.value}
        aria-invalid={invalid}
        onChange={(e) => field.set(e.target.value)}
        className={SETTINGS_CONTROL_WIDTHS.textWide}
      />
    </SettingRow>
  )
}
