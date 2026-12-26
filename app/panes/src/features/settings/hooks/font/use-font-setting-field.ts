import { useEffect } from 'react'
import { useFontSelection } from '@/features/settings/hooks/font/use-font-selection'
import { useSettingField } from '@/features/settings/hooks/use-setting-field'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

type FontSetting = 'fontFamily' | 'uiFontFamily' | 'headingFontFamily'

export function useFontSettingField(setting: FontSetting) {
  const monospaceOnly = setting === 'fontFamily'
  const field = useSettingField(setting)
  const { resolvedValue, fontOptions } = useFontSelection(field.value, { monospaceOnly })
  const { value } = field

  useEffect(() => {
    if (value !== resolvedValue) useSettingsStore.getState().updateSetting(setting, resolvedValue)
  }, [setting, value, resolvedValue])

  return { field, resolvedValue, fontOptions }
}
