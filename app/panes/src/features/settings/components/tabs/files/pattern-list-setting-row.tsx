import { useEffect, useState } from 'react'
import { SettingRow } from '@/features/settings/components/form/setting-row'
import { getDefaultSetting, useSettingsStore } from '@/features/settings/stores/settings-store'
import { cn } from '@/lib/styling/class-names'
import { LITERAL_TEXT } from '@/lib/interaction/literal-text'

type PatternSetting = 'hiddenFilePatterns' | 'hiddenDirectoryPatterns'

interface PatternListSettingRowProps {
  setting: PatternSetting
  label: string
  placeholder: string
}

const parsePatterns = (input: string) =>
  input
    .split(',')
    .map((p) => p.trim())
    .filter((p) => p.length > 0)

function commitOnEnter(event: React.KeyboardEvent, commit: () => void) {
  if (event.key !== 'Enter' || event.shiftKey) return
  event.preventDefault()
  commit()
}

export function PatternListSettingRow({ setting, label, placeholder }: PatternListSettingRowProps) {
  const patterns = useSettingsStore((s) => s.settings[setting])
  const updateSetting = useSettingsStore((s) => s.updateSetting)
  const [input, setInput] = useState(() => patterns.join(', '))

  useEffect(() => {
    setInput(patterns.join(', '))
  }, [patterns])

  const commit = () => updateSetting(setting, parsePatterns(input))
  const defaults = getDefaultSetting(setting)

  return (
    <SettingRow
      label={label}
      description="Comma-separated glob patterns"
      onReset={() => updateSetting(setting, defaults)}
      canReset={patterns.join(',') !== defaults.join(',')}
    >
      <textarea
        {...LITERAL_TEXT}
        value={input}
        onChange={(e) => setInput(e.target.value)}
        onBlur={commit}
        onKeyDown={(e) => commitOnEnter(e, commit)}
        aria-label={label}
        placeholder={placeholder}
        rows={2}
        className={cn(
          'ui-font ui-text-sm w-48 max-w-full resize-none rounded-md border border-border bg-muted px-2 py-1.5 text-foreground outline-none placeholder:text-muted-foreground focus:border-ring',
        )}
      />
    </SettingRow>
  )
}
