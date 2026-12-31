import { useMemo } from 'react'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import type { PermissionTarget } from '@/features/agent/composer/permission/permission-target'
import { usePermissionLevel } from '@/features/agent/composer/permission/use-permission-level'
import {
  effortLabel,
  effortLevelsFor,
  resolveEffort,
} from '@/features/agent/controls/model/agent-selection-efforts'
import { useProviderPictures } from '@/features/agent/controls/model/provider-pictures'
import { useShellSheet } from '@/lib/shell/sheet/use-shell-sheet'
import type { WishAnswer } from '@/sdk/wish/answer/wish-answer'
import type { ModelsWish } from '@/sdk/wish/ask/models-wish'
import type { WishIcon } from '@/sdk/wish/part/wish-icon'
import type { WishProvider } from '@/sdk/wish/part/wish-provider'

const TITLE = 'Model'
const NO_PICTURE: WishIcon = { kind: 'symbol', name: 'Robot' }

type LevelChoice = ReturnType<typeof usePermissionLevel>

interface ModelSheetProps {
  catalogue: AgentProvider[]
  provider?: AgentProvider
  model: string
  effort: string
  permission?: PermissionTarget
  onSelectionChange: (provider: string, model: string, effort: string) => void
  close: () => void
}

function iconOf(picture: string | null | undefined): WishIcon {
  return picture ? { kind: 'picture', data: picture } : NO_PICTURE
}

function wishProvider(
  { id, displayName, models = [] }: AgentProvider,
  picture: string | null | undefined,
): WishProvider {
  return {
    id,
    title: displayName,
    icon: iconOf(picture),
    models: models.map((model) => ({ id: model, title: model })),
  }
}

function useModelsWish(props: ModelSheetProps, { options, level }: LevelChoice): ModelsWish {
  const { catalogue, provider, model, effort } = props
  const pictures = useProviderPictures(catalogue)
  const providers = useMemo(
    () => catalogue.map((offered) => wishProvider(offered, pictures[offered.id])),
    [catalogue, pictures],
  )
  const permissions = options.map(({ value, label, description }) => ({
    id: value,
    title: label,
    detail: description,
  }))
  return {
    kind: 'models',
    title: TITLE,
    providers,
    provider: provider?.id,
    model: model || undefined,
    efforts: effortLevelsFor(provider, model).map((id) => ({ id, title: effortLabel(id) })),
    effort: effort || undefined,
    permissions,
    permission: level || undefined,
  }
}

export function ModelSheet(props: ModelSheetProps) {
  const { catalogue, provider, model, effort, onSelectionChange, close } = props
  const levels = usePermissionLevel(props.permission ?? null)
  const pickModel = (providerId: string, picked: string) => {
    const target = catalogue.find(({ id }) => id === providerId)
    if (!target) return
    onSelectionChange(target.id, picked, resolveEffort(target, picked, effort))
    close()
  }
  const pickPermission = (picked: string) =>
    levels.setLevel(levels.options.find(({ value }) => value === picked)?.value ?? null)
  const onAnswer = (answer: WishAnswer) => {
    switch (answer.kind) {
      case 'pickModel':
        return pickModel(answer.provider, answer.model)
      case 'pickEffort':
        return onSelectionChange(provider?.id ?? '', model, answer.effort)
      case 'pickPermission':
        return pickPermission(answer.permission)
      case 'closed':
        return close()
    }
  }
  useShellSheet(useModelsWish(props, levels), onAnswer)
  return null
}
