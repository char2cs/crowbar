import { SettingRow } from '@/features/settings/components/row/setting-row'
import { useSettingField } from '@/features/settings/hooks/field/use-setting-field'
import { Switch } from '@/components/ui/toggle/switch'

export function RespectGitignoreSettingRow() {
  const field = useSettingField('showGitignoredFilesInFileTree')
  return (
    <SettingRow
      label="Respect .gitignore"
      description="Hide files matched by root and nested .gitignore files"
      onReset={field.reset}
      canReset={field.canReset}
    >
      <Switch checked={!field.value} onChange={(checked) => field.set(!checked)} size="sm" />
    </SettingRow>
  )
}
