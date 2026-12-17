import { PermissionLevelRow } from '@/features/settings/components/tabs/permission-level-row'
import { useDefaultPermissionLevel } from '@/features/settings/hooks/use-default-permission-level'

export function DefaultPermissionLevelSetting() {
  const { level, change } = useDefaultPermissionLevel()
  return <PermissionLevelRow level={level} onChange={change} />
}
