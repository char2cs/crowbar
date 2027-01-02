import { useState } from 'react'
import { useStore } from 'zustand'
import { NO_DRAFT, type DraftTarget } from '@/entries/document/draft-target'
import { selectSpaces, selectTrees, useSelect } from '@/core/entities/selection/select'
import { RANK, type TreeRow } from '@/core/entities/sidebar/tree/tree-row'
import { FieldChip } from '@/features/agent/composer/new-thread-footer/chip/field-chip'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import type { SlotChoice } from '@/sdk/slot/slot-choice'
import type { SlotField } from '@/sdk/slot/field/slot-field'

const PLACE = 'Place'
const NO_ROWS: TreeRow[] = []

interface PlaceChipProps {
  paneId: string
  onPlace?: (folderId: string) => void
  onSettled: () => void
}

function choiceOf(value: string, label: string): SlotChoice {
  return { value, label, enabled: true }
}

function folderChoice({ id, label, rank, parentId }: TreeRow): SlotChoice[] {
  const isOffered = rank === RANK.folder && parentId === null && label !== ''
  return isOffered ? [choiceOf(id, label)] : []
}

function usePlaces({ spaceId, parentThreadId }: DraftTarget): SlotChoice[] {
  const name = useSelect((s) => selectSpaces(s).find(({ id }) => id === spaceId)?.name)
  const rows = useSelect((s) => selectTrees(s)[spaceId]) ?? NO_ROWS
  if (!name) return []
  return [choiceOf(spaceId, name), ...(parentThreadId ? [] : rows.flatMap(folderChoice))]
}

function placeField(places: SlotChoice[]): SlotField {
  const value = { kind: 'fixed', value: places } as const
  return { id: PLACE, label: PLACE, required: true, kind: { kind: 'select', value } }
}

export function PlaceChip({ paneId, onPlace, onSettled }: PlaceChipProps) {
  const target = useStore(windowPaneStore, (state) => state.panes[paneId]?.draft ?? NO_DRAFT)
  const { spaceId, folderId } = target
  const [startedInSpace] = useState(folderId === '')
  const places = usePlaces(target)
  const isOwnedByFooter = folderId !== '' && !startedInSpace
  const [space] = places
  if (isOwnedByFooter || !space) return null
  if (!onPlace || places.length === 1) return <span className="chip">{space.label}</span>
  return (
    <FieldChip
      extensionId=""
      field={placeField(places)}
      value={folderId || spaceId}
      target={target}
      onChange={(place) => onPlace(place === spaceId ? '' : String(place))}
      onDone={onSettled}
    />
  )
}
