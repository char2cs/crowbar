import { ArrowClockwise } from '@phosphor-icons/react'
import { Button } from '@/components/ui/button/button'
import { Select, SelectContent } from '@/components/ui/select/select'
import { SelectTrigger } from '@/components/ui/select/select-trigger'
import { SelectValue } from '@/components/ui/select/select-value'
import { SelectItem } from '@/components/ui/select/select-item'
import { SettingRow } from '@/features/settings/components/row/setting-row'
import { SETTINGS_CONTROL_WIDTHS } from '@/features/settings/components/row/settings-control-widths'
import Section from '@/features/settings/components/row/settings-section'
import { useSettingField } from '@/features/settings/hooks/field/use-setting-field'
import type { Settings } from '@/features/settings/types/state/settings'
import { getBuildInfo } from '@/lib/build/build-info'

type BuildBadgeMode = Settings['buildBadgeOverride']

const BUILD_BADGE_OPTIONS: { value: BuildBadgeMode; label: string }[] = [
  { value: 'auto', label: `Auto (detected: ${getBuildInfo().channel})` },
  { value: 'dev', label: 'Force: Development' },
  { value: 'nightly', label: 'Force: Nightly' },
  { value: 'beta', label: 'Force: Beta' },
  { value: 'release', label: 'Force: Release' },
  { value: 'off', label: 'Off' },
]

function nextBadgeMode(current: BuildBadgeMode): BuildBadgeMode {
  const index = BUILD_BADGE_OPTIONS.findIndex((opt) => opt.value === current)
  return BUILD_BADGE_OPTIONS.at((index + 1) % BUILD_BADGE_OPTIONS.length)?.value ?? current
}

function BuildBadgeSelect({
  value,
  onChange,
}: {
  value: BuildBadgeMode
  onChange: (mode: BuildBadgeMode) => void
}) {
  return (
    <Select value={value} onValueChange={(v) => onChange(v as BuildBadgeMode)}>
      <SelectTrigger className={SETTINGS_CONTROL_WIDTHS.wide} size="sm">
        <SelectValue />
      </SelectTrigger>
      <SelectContent>
        {BUILD_BADGE_OPTIONS.map((opt) => (
          <SelectItem key={opt.value} value={opt.value}>
            {opt.label}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  )
}

export function BuildBadgeSection() {
  const field = useSettingField('buildBadgeOverride')

  return (
    <Section
      title="Build Badge"
      description="The build-state indicator in the sidebar header's dead space, next to the traffic lights."
    >
      <SettingRow
        label="Mode"
        description="Auto detects the channel from the running build. Force a state to preview it regardless of the actual build, or cycle through every state."
        onReset={field.reset}
        canReset={field.canReset}
      >
        <div className="flex items-center gap-1">
          <BuildBadgeSelect value={field.value} onChange={field.set} />
          <Button
            type="button"
            variant="outline"
            size="icon-sm"
            onClick={() => field.set(nextBadgeMode(field.value))}
            tooltip="Cycle to the next mode"
            tooltipSide="bottom"
            aria-label="Cycle build badge mode"
          >
            <ArrowClockwise />
          </Button>
        </div>
      </SettingRow>
    </Section>
  )
}
