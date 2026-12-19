import { useCallback, useRef, useState, type RefObject } from 'react'
import { LockSimpleIcon } from '@phosphor-icons/react'
import { PERMISSION_LEVEL_OPTIONS } from '@/features/agent/api/provider/agent-providers-api'
import type { PermissionLevel } from '@/features/agent/api/provider/permission-level'
import type { PermissionTarget } from '@/features/agent/composer/permission/permission-target'
import { usePermissionLevel } from '@/features/agent/composer/permission/use-permission-level'
import { CheckIcon, UpDownIcon } from '@/features/agent/shared/agent-icons'
import { Dropdown } from '@/components/ui/dropdown/dropdown'
import { WithTooltip } from '@/components/ui/tooltip/with-tooltip'

const ICON_SIZE = 12
const MENU_WIDTH = 332
const RISKY_LEVEL = 'full-auto'

type LevelOption = (typeof PERMISSION_LEVEL_OPTIONS)[number]

interface ChipButtonProps {
  current: LevelOption | undefined
  open: boolean
  anchorRef: RefObject<HTMLButtonElement | null>
  onToggle: () => void
}

function ChipButton({ current, open, anchorRef, onToggle }: ChipButtonProps) {
  return (
    <button
      ref={anchorRef}
      type="button"
      className="chip"
      data-testid="chat-permission-level-chip"
      aria-label={`Permission level for this chat: ${current?.label ?? 'not set'}`}
      aria-haspopup="menu"
      aria-expanded={open}
      onClick={onToggle}
    >
      <LockSimpleIcon size={ICON_SIZE} />
      <span className="mode">{current?.label ?? 'Permission'}</span>
      <UpDownIcon size={ICON_SIZE} className="opacity-55" />
    </button>
  )
}

interface LevelRowProps {
  option: LevelOption
  selected: boolean
  onPick: (level: PermissionLevel) => void
}

function LevelRow({ option, selected, onPick }: LevelRowProps) {
  return (
    <button
      type="button"
      role="menuitemradio"
      aria-checked={selected}
      className="lvl-row"
      data-selected={selected || undefined}
      data-risk={option.value === RISKY_LEVEL || undefined}
      onClick={() => onPick(option.value)}
    >
      <span>
        <b>{option.label}</b>
        <small>{option.description}</small>
      </span>
      {selected && <CheckIcon size={ICON_SIZE} className="lvl-check" />}
    </button>
  )
}

interface LevelMenuProps {
  open: boolean
  onClose: () => void
  anchorRef: RefObject<HTMLButtonElement | null>
  options: LevelOption[]
  level: PermissionLevel | ''
  onPick: (value: PermissionLevel) => void
}

function LevelMenu({ open, onClose, anchorRef, options, level, onPick }: LevelMenuProps) {
  return (
    <Dropdown
      isOpen={open}
      onClose={onClose}
      anchorRef={anchorRef}
      anchorSide="top"
      anchorAlign="start"
      className="chat-menu"
      style={{ width: MENU_WIDTH }}
    >
      <div role="menu" aria-label="Permission level" className="p-1">
        {options.map((opt) => (
          <LevelRow key={opt.value} option={opt} selected={opt.value === level} onPick={onPick} />
        ))}
      </div>
    </Dropdown>
  )
}

export function PermissionLevelChip({ target }: { target: PermissionTarget }) {
  const { options, level, setLevel } = usePermissionLevel(target)
  const anchorRef = useRef<HTMLButtonElement>(null)
  const [open, setOpen] = useState(false)
  const close = useCallback(() => setOpen(false), [])
  const pick = (value: PermissionLevel) => {
    setLevel(value)
    close()
  }
  if (options.length === 0) return null
  const current = options.find((opt) => opt.value === level)
  const chip = (
    <ChipButton
      current={current}
      open={open}
      anchorRef={anchorRef}
      onToggle={() => setOpen((was) => !was)}
    />
  )

  return (
    <>
      <WithTooltip content="What the agent may do without asking" trigger={chip} />
      <LevelMenu
        open={open}
        onClose={close}
        anchorRef={anchorRef}
        options={options}
        level={level}
        onPick={pick}
      />
    </>
  )
}
