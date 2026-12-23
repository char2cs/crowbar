import type { PermissionLevel } from '@/core/entities/wire/chat/permission-level'

export type NativeModelPicker = {
  open: boolean
  providers: {
    id: string
    name: string
    icon: string | null
    fallbackIcon: string
    models: { id: string; name: string }[]
  }[]
  selected: { providerId: string; modelId: string } | null
  efforts: string[]
  effort: string | null
  permission: {
    levels: { value: PermissionLevel; label: string; description: string }[]
    level: PermissionLevel | ''
  } | null
}
