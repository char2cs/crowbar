import { CheckIcon } from '@phosphor-icons/react'
import type { SlotComposerAction } from '@/sdk/slot-composer-action'
import { slotGlyphOf } from '@/features/agent/composer/slot/slot-icon'

const ACTION_ICON_PX = 16

function iconOf(action: SlotComposerAction) {
  const { Icon } = slotGlyphOf(action.icon)
  return action.checked === true ? (
    <CheckIcon size={ACTION_ICON_PX} />
  ) : (
    <Icon size={ACTION_ICON_PX} />
  )
}

function itemOf(action: SlotComposerAction, run: (action: SlotComposerAction) => void) {
  return {
    id: `${action.extensionId}/${action.id}`,
    label: action.label,
    icon: iconOf(action),
    glyph: slotGlyphOf(action.icon).native,
    checked: action.checked === true,
    disabled: !action.enabled,
    run: () => run(action),
  }
}

export function composerActionItems(
  actions: SlotComposerAction[],
  run: (action: SlotComposerAction) => void,
) {
  return actions.map((action) => itemOf(action, run))
}
