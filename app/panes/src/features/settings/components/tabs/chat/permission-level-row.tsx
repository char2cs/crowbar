<<<<<<< HEAD:app/panes/src/features/settings/components/tabs/chat/permission-level-row.tsx
import { PERMISSION_LEVEL_OPTIONS } from '@/features/agent/api/provider/agent-providers-api'
import type { PermissionLevel } from '@/features/agent/api/provider/permission-level'
import { Select, SelectContent } from '@/components/ui/select/select'
import { SelectItem } from '@/components/ui/select/select-item'
import { SelectTrigger } from '@/components/ui/select/select-trigger'
import { SelectValue } from '@/components/ui/select/select-value'
import { SettingRow } from '@/features/settings/components/row/setting-row'
import { SETTINGS_CONTROL_WIDTHS } from '@/features/settings/components/row/settings-control-widths'
=======
import { PERMISSION_LEVEL_OPTIONS } from '@/features/agent/api/provider/agent-providers-api'
import type { PermissionLevel } from '@/features/agent/api/provider/permission-level'
import { Select, SelectContent } from '@/components/ui/select/select'
import { SelectItem } from '@/components/ui/select/select-item'
import { SelectTrigger } from '@/components/ui/select/select-trigger'
import { SelectValue } from '@/components/ui/select/select-value'
import { SettingRow } from '@/features/settings/components/row/setting-row'
import { SETTINGS_CONTROL_WIDTHS } from '@/features/settings/components/row/settings-control-widths'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/settings/components/tabs/permission-level-row.tsx

interface PermissionLevelRowProps {
  level: PermissionLevel
  onChange: (value: PermissionLevel | null) => void
}

export function PermissionLevelRow({ level, onChange }: PermissionLevelRowProps) {
  return (
    <SettingRow
      label="Default permission level"
      description="How much of a new chat's tool-call approval is answered automatically."
    >
      <Select items={PERMISSION_LEVEL_OPTIONS} value={level} onValueChange={onChange}>
        <SelectTrigger
          data-testid="default-permission-level-trigger"
          size="sm"
          className={SETTINGS_CONTROL_WIDTHS.default}
        >
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          {PERMISSION_LEVEL_OPTIONS.map((opt) => (
            <SelectItem
              key={opt.value}
              value={opt.value}
              data-testid={`default-permission-level-option-${opt.value}`}
            >
              {opt.label}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    </SettingRow>
  )
}
