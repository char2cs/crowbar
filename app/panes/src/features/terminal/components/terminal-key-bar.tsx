import { useEffect, type MouseEvent, type ReactNode } from 'react'
import { ArrowDownIcon, ArrowLeftIcon, ArrowRightIcon, ArrowUpIcon } from '@phosphor-icons/react'
import { cn } from '@/lib/styling/class-names'
import { useControlKeyStore } from '../stores/control-key-store'

const ARROWS = [
  { Icon: ArrowUpIcon, name: 'Arrow up', letter: 'A' },
  { Icon: ArrowDownIcon, name: 'Arrow down', letter: 'B' },
  { Icon: ArrowLeftIcon, name: 'Arrow left', letter: 'D' },
  { Icon: ArrowRightIcon, name: 'Arrow right', letter: 'C' },
] as const

const KEY_SHAPE =
  'flex h-11 min-w-0 items-center justify-center rounded-[10px] font-mono text-[calc(13px*min(var(--app-ui-scale,1),1.25))]'
const ARROW_PX = 16
const CTRL_MODIFIER = '1;5'

interface KeyProps {
  name: string
  held?: boolean
  onPress: () => void
  children: ReactNode
}

function Key({ name, held, onPress, children }: KeyProps) {
  const ground = held ? 'bg-primary text-primary-foreground' : 'bg-muted text-foreground'
  return (
    <button
      type="button"
      aria-label={name}
      aria-pressed={held}
      className={cn(KEY_SHAPE, ground, 'active:opacity-70')}
      onClick={onPress}
    >
      {children}
    </button>
  )
}

const keepFocus = (event: MouseEvent) => event.preventDefault()

interface TerminalKeyBarProps {
  sessionId: string
  onSend: (bytes: string) => void
  className?: string
}

export function TerminalKeyBar({ sessionId, onSend, className }: TerminalKeyBarProps) {
  const held = useControlKeyStore((state) => state.heldFor === sessionId)
  const toggle = useControlKeyStore((state) => state.toggle)
  const release = useControlKeyStore((state) => state.release)
  useEffect(() => () => release(sessionId), [release, sessionId])

  function send(bytes: string) {
    release(sessionId)
    onSend(bytes)
  }

  return (
    <div
      role="toolbar"
      aria-label="Terminal keys"
      onMouseDown={keepFocus}
      className={cn('grid shrink-0 grid-cols-7 gap-1.5 px-3 py-1.5', className)}
    >
      <Key name="Escape" onPress={() => send('\x1b')}>
        esc
      </Key>
      <Key name="Tab" onPress={() => send('\t')}>
        tab
      </Key>
      <Key name="Control" held={held} onPress={() => toggle(sessionId)}>
        ctrl
      </Key>
      {ARROWS.map(({ Icon, name, letter }) => (
        <Key
          key={name}
          name={name}
          onPress={() => send(`\x1b[${held ? CTRL_MODIFIER : ''}${letter}`)}
        >
          <Icon size={ARROW_PX} />
        </Key>
      ))}
    </div>
  )
}
