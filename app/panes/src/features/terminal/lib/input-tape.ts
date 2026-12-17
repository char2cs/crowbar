import { useInputTapeStore } from '@/features/terminal/stores/input-tape-store'

const C0_MAX = 0x1f
const DELETE = 0x7f
const HEX_RADIX = 16
const HEX_WIDTH = 2
const DOM: InputTapeKind = 'dom'

type InputTapeKind = 'dom' | 'write' | 'send'

type TapeMeta = Record<string, string | number | boolean>

export interface InputTapeEntry {
  t: number
  kind: InputTapeKind
  label: string
  data?: string
  meta?: TapeMeta
}

export interface InputTapeDump {
  dropped: number
  entries: InputTapeEntry[]
}

const NAMED_CONTROLS: Record<string, string> = {
  '\u001b': '\\e',
  '\r': '\\r',
  '\n': '\\n',
  '\t': '\\t',
}

const KEY_TYPES = ['keydown', 'keypress', 'keyup']
const INPUT_TYPES = ['beforeinput', 'input']
const COMPOSITION_TYPES = ['compositionstart', 'compositionupdate', 'compositionend']

function readableChar(ch: string): string {
  const code = ch.charCodeAt(0)
  if (code > C0_MAX && code !== DELETE) return ch
  return NAMED_CONTROLS[ch] ?? `\\x${code.toString(HEX_RADIX).padStart(HEX_WIDTH, '0')}`
}

function readable(data: string): string {
  return [...data].map(readableChar).join('')
}

export function recordInputTape(
  kind: InputTapeKind,
  label: string,
  data?: string,
  meta?: TapeMeta,
): void {
  useInputTapeStore.getState().record({
    t: Math.round(typeof performance !== 'undefined' ? performance.now() : 0),
    kind,
    label,
    ...(data === undefined ? {} : { data: readable(data) }),
    ...(meta === undefined ? {} : { meta }),
  })
}

function valueOf(event: Event): string {
  return (event.currentTarget as HTMLTextAreaElement).value
}

function onKey(event: Event): void {
  const e = event as KeyboardEvent
  recordInputTape(DOM, e.type, e.key, {
    code: e.code,
    keyCode: e.keyCode,
    shift: e.shiftKey,
    alt: e.altKey,
    ctrl: e.ctrlKey,
    meta: e.metaKey,
    repeat: e.repeat,
    composing: e.isComposing,
    value: valueOf(event),
  })
}

function onInput(event: Event): void {
  const e = event as InputEvent
  recordInputTape(DOM, e.type, e.data ?? '', {
    inputType: e.inputType,
    composing: e.isComposing,
    value: valueOf(event),
  })
}

function onComposition(event: Event): void {
  const e = event as CompositionEvent
  recordInputTape(DOM, e.type, e.data ?? '', { value: valueOf(event) })
}

const LISTENERS = [
  { types: KEY_TYPES, listener: onKey },
  { types: INPUT_TYPES, listener: onInput },
  { types: COMPOSITION_TYPES, listener: onComposition },
]

export function observeInputEvents(textarea: HTMLTextAreaElement): () => void {
  const toggle = (method: 'addEventListener' | 'removeEventListener') =>
    LISTENERS.forEach(({ types, listener }) =>
      types.forEach((type) => textarea[method](type, listener, true)),
    )
  toggle('addEventListener')
  return () => toggle('removeEventListener')
}

export function installInputTapeGlobal(): void {
  if (typeof window === 'undefined') return
  const host = window as unknown as Record<string, unknown>
  host.__crowbarInputTape = (options?: { copy?: boolean; clear?: boolean }) => {
    const dump = useInputTapeStore.getState().dump()
    if (options?.copy) void navigator.clipboard?.writeText(JSON.stringify(dump, null, 2))
    if (options?.clear) useInputTapeStore.getState().clear()
    return dump
  }
}
