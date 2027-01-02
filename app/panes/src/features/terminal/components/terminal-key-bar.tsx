import { useState, type FormEvent, type KeyboardEvent } from 'react'
import {
  ArrowDownIcon,
  ArrowLeftIcon,
  ArrowRightIcon,
  ArrowUpIcon,
  PaperPlaneRightIcon,
} from '@phosphor-icons/react'
import { Button } from '@/components/ui/button/button'
import { Input } from '@/components/ui/input/input'
import { ctrlChord, resolveLineKey } from '../lib/input/terminal-line-keys'

const KEYS = [
  { label: 'Esc', name: 'Escape', bytes: '\x1b' },
  { label: 'Tab', name: 'Tab', bytes: '\t' },
] as const

const ARROWS = [
  { Icon: ArrowLeftIcon, name: 'Arrow left', bytes: '\x1b[D' },
  { Icon: ArrowUpIcon, name: 'Arrow up', bytes: '\x1b[A' },
  { Icon: ArrowDownIcon, name: 'Arrow down', bytes: '\x1b[B' },
  { Icon: ArrowRightIcon, name: 'Arrow right', bytes: '\x1b[C' },
] as const

const KEY_CLASS = 'pointer-coarse:h-auto pointer-coarse:min-h-8 sm:pointer-coarse:min-h-7'

interface KeyRowProps {
  ctrl: boolean
  onToggleCtrl: () => void
  onSend: (bytes: string) => void
}

function KeyRow({ ctrl, onToggleCtrl, onSend }: KeyRowProps) {
  return (
    <div className="flex items-center gap-1 overflow-x-auto pointer-coarse:-my-2 pointer-coarse:gap-4 pointer-coarse:py-2">
      {KEYS.map(({ label, name, bytes }) => (
        <Button
          key={name}
          variant="outline"
          size="sm"
          className={KEY_CLASS}
          aria-label={name}
          onClick={() => onSend(bytes)}
        >
          {label}
        </Button>
      ))}
      <Button
        variant={ctrl ? 'default' : 'outline'}
        size="sm"
        className={KEY_CLASS}
        aria-label="Control"
        aria-pressed={ctrl}
        onClick={onToggleCtrl}
      >
        Ctrl
      </Button>
      {ARROWS.map(({ Icon, name, bytes }) => (
        <Button
          key={name}
          variant="outline"
          size="icon-sm"
          aria-label={name}
          onClick={() => onSend(bytes)}
        >
          <Icon />
        </Button>
      ))}
    </div>
  )
}

function useTypedLine(onSend: (bytes: string) => void) {
  const [line, setLine] = useState('')
  const [ctrl, setCtrl] = useState(false)

  function sendWhole(bytes: string) {
    setLine('')
    onSend(bytes)
  }

  function change(next: string) {
    const chord = ctrl ? ctrlChord(next.slice(-1)) : null
    if (chord === null) return setLine(next)
    setCtrl(false)
    sendWhole(chord)
  }

  function press(event: KeyboardEvent) {
    const bytes = resolveLineKey(event.nativeEvent, line)
    if (bytes === null) return
    event.preventDefault()
    sendWhole(bytes)
  }

  function submit(event: FormEvent) {
    event.preventDefault()
    sendWhole(`${line}\r`)
  }

  return { line, ctrl, toggleCtrl: () => setCtrl((on) => !on), change, press, submit }
}

export function TerminalKeyBar({ onSend }: { onSend: (bytes: string) => void }) {
  const typed = useTypedLine(onSend)

  return (
    <div className="flex shrink-0 flex-col gap-2 pointer-coarse:gap-3 border-t bg-background px-2 pt-2 pb-[calc(env(safe-area-inset-bottom)+0.5rem)]">
      <KeyRow ctrl={typed.ctrl} onToggleCtrl={typed.toggleCtrl} onSend={onSend} />
      <form className="flex items-center gap-2" onSubmit={typed.submit}>
        <label className="flex min-w-0 flex-1 pointer-coarse:-my-1.25 pointer-coarse:py-1.25">
          <Input
            aria-label="Terminal input"
            value={typed.line}
            onChange={(e) => typed.change(e.target.value)}
            onKeyDown={typed.press}
            autoCapitalize="off"
            autoCorrect="off"
            spellCheck={false}
            className="font-mono"
          />
        </label>
        <Button type="submit" size="icon" aria-label="Send line">
          <PaperPlaneRightIcon />
        </Button>
      </form>
    </div>
  )
}
