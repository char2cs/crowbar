import { PermissionLevelRow } from '@/features/settings/components/tabs/chat/permission-level-row'
import { useDefaultPermissionLevel } from '@/features/settings/hooks/provider/use-default-permission-level'

export function DefaultPermissionLevelSetting() {
  const { level, change } = useDefaultPermissionLevel()
  return <PermissionLevelRow level={level} onChange={change} />
}
