import { ChatCircleIcon, ColumnsIcon, TerminalWindowIcon } from '@phosphor-icons/react'
import type { Icon } from '@phosphor-icons/react'
import { Tabs as TabsPrimitive } from '@base-ui/react/tabs'
import { SegmentedControl } from '@/components/ui/segmented-control/segmented-control'
import { SegmentedControlItem } from '@/components/ui/segmented-control/segmented-control-item'
import { Tabs } from '@/components/ui/tabs/tabs'
import type { ChatPresentation } from '@/features/settings/lib/chat/chat-presentation'

interface ViewSwitchProps {
  presentation: ChatPresentation
  splitEnabled?: boolean
  handoverBlocked?: boolean
  onSelect: (next: ChatPresentation) => void
}

interface Face {
  value: ChatPresentation
  label: string
  Glyph: Icon
  handsOver: boolean
}

const SEGMENT = 'h-7 w-10 rounded-full px-0 sm:h-7'
const GLYPH_PX = 18
const TERMINAL: ChatPresentation = 'terminal'

const FACES: Face[] = [
  { value: 'chat', label: 'Chat', Glyph: ChatCircleIcon, handsOver: true },
  { value: TERMINAL, label: 'Terminal', Glyph: TerminalWindowIcon, handsOver: true },
  { value: 'split', label: 'Split', Glyph: ColumnsIcon, handsOver: false },
]

function FaceTab({ face, disabled }: { face: Face; disabled: boolean }) {
  return (
    <SegmentedControlItem
      render={<TabsPrimitive.Tab value={face.value} aria-label={face.label} disabled={disabled} />}
      className={SEGMENT}
    >
      <face.Glyph size={GLYPH_PX} />
    </SegmentedControlItem>
  )
}

export function ViewSwitch({
  presentation,
  splitEnabled,
  handoverBlocked,
  onSelect,
}: ViewSwitchProps) {
  const blocked = (face: Face) =>
    Boolean(handoverBlocked) &&
    face.handsOver &&
    (face.value === TERMINAL) !== (presentation === TERMINAL)
  const faces = FACES.filter((face) => splitEnabled || face.value !== 'split')
  return (
    <Tabs
      value={presentation}
      onValueChange={(next) => onSelect(next as ChatPresentation)}
      className="viewswitch gap-0"
    >
      <SegmentedControl
        className="rounded-full border border-input"
        render={<TabsPrimitive.List aria-label="View" activateOnFocus />}
      >
        {faces.map((face) => (
          <FaceTab key={face.value} face={face} disabled={blocked(face)} />
        ))}
      </SegmentedControl>
    </Tabs>
  )
}
