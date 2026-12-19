import {
  DndContext,
  KeyboardSensor,
  PointerSensor,
  closestCenter,
  useSensor,
  useSensors,
} from '@dnd-kit/core'
import type { DragEndEvent } from '@dnd-kit/core'
import {
  SortableContext,
  sortableKeyboardCoordinates,
  verticalListSortingStrategy,
} from '@dnd-kit/sortable'
import { useCallback, useMemo } from 'react'
<<<<<<< HEAD:app/panes/src/features/settings/components/tabs/provider-order/sortable-provider-list.tsx
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { SettingsCard } from '@/features/settings/components/row/settings-card'
import { ProviderColumnHeader } from '@/features/settings/components/tabs/provider/provider-column-header'
import { reorderProviderIds } from '@/features/settings/components/tabs/provider/provider-preferences'
import { SortableProviderRow } from '@/features/settings/components/tabs/provider-order/sortable-provider-row'
import { cn } from '@/lib/styling/class-names'
import { IS_MOBILE } from '@/lib/bridge/platform'
import type { ProviderToggle } from '@/features/settings/hooks/provider/provider-toggle'
=======
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { SettingsCard } from '@/features/settings/components/row/settings-card'
import { ProviderColumnHeader } from '@/features/settings/components/tabs/provider/provider-column-header'
import { reorderProviderIds } from '@/features/settings/components/tabs/provider/provider-preferences'
import { SortableProviderRow } from '@/features/settings/components/tabs/provider-order/sortable-provider-row'
import { cn } from '@/lib/styling/class-names'
import { IS_MOBILE } from '@/lib/bridge/platform'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/settings/components/tabs/sortable-provider-list.tsx

const DRAG_ACTIVATION_DISTANCE = 6

interface SortableProviderListProps {
  providers: AgentProvider[]
  onToggle: (change: ProviderToggle) => void
  onToggleTools: (change: ProviderToggle) => void
  onReorder: (orderedIds: string[]) => void
}

function useDragReorder(providers: AgentProvider[], onReorder: (orderedIds: string[]) => void) {
  return useCallback(
    (event: DragEndEvent) => {
      if (!event.over) return
      const activeId = String(event.active.id)
      const overId = String(event.over.id)
      if (activeId === overId) return
      onReorder(
        reorderProviderIds(
          providers.map((p) => p.id),
          activeId,
          overId,
        ),
      )
    },
    [providers, onReorder],
  )
}

export function SortableProviderList({
  providers,
  onToggle,
  onToggleTools,
  onReorder,
}: SortableProviderListProps) {
  const sensors = useSensors(
    useSensor(PointerSensor, { activationConstraint: { distance: DRAG_ACTIVATION_DISTANCE } }),
    useSensor(KeyboardSensor, { coordinateGetter: sortableKeyboardCoordinates }),
  )
  const handleDragEnd = useDragReorder(providers, onReorder)
  const providerIds = useMemo(() => providers.map((p) => p.id), [providers])

  return (
    <>
      <p
        className={cn('ui-font ui-text-sm pb-1 text-muted-foreground', IS_MOBILE ? 'px-4' : 'px-1')}
      >
        Drag to set which agent a new chat opens first, and turn one off to hide it from every New
        chat surface. Tools lets that agent use Crowbar itself — reading your workspaces and leaving
        review comments; turn it off and the agent still runs, with no way in.
      </p>
      <ProviderColumnHeader />
      <DndContext sensors={sensors} collisionDetection={closestCenter} onDragEnd={handleDragEnd}>
        <SortableContext items={providerIds} strategy={verticalListSortingStrategy}>
          <SettingsCard className={IS_MOBILE ? undefined : 'space-y-1'}>
            {providers.map((provider) => (
              <SortableProviderRow
                key={provider.id}
                provider={provider}
                onToggle={onToggle}
                onToggleTools={onToggleTools}
              />
            ))}
          </SettingsCard>
        </SortableContext>
      </DndContext>
    </>
  )
}
