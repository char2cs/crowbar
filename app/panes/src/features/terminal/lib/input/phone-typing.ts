import type { Terminal } from '@xterm/xterm'
import type { ControlKey } from './control-key'
import { ctrlChord } from './terminal-line-keys'
import { typedChange } from './typed-change'

const DELETE = '\x7f'
const RETURN = '\r'
const NEWLINE = '\n'
const BACKSPACE = 'Backspace'
const NOT_TEXT_YET = [BACKSPACE, 'Dead', 'Unidentified']
const IME_KEY_CODE = 229
const ERASES_UNSEEN: Partial<Record<string, string>> = {
  deleteWordBackward: '\x1b\x7f',
  deleteSoftLineBackward: '\x15',
  deleteHardLineBackward: '\x15',
}
const PASTED = ['insertFromPaste', 'insertFromDrop']
const FILLER = `${'_ '.repeat(49)}_`
const ENOUGH_FILLER = FILLER.slice(0, 20)
const PREVIEW = '.composition-view'
const SHOWN = 'active'
const IME_MIN_SIZE = '1px'

export function forgetTyped(textarea: HTMLTextAreaElement): void {
  textarea.value = FILLER
  textarea.setSelectionRange(FILLER.length, FILLER.length)
}

export function isTypedByKeyboard(event: KeyboardEvent): boolean {
  const isChord = event.ctrlKey || event.altKey || event.metaKey
  if (isChord) return false
  if (event.isComposing || event.keyCode === IME_KEY_CODE) return true
  return NOT_TEXT_YET.includes(event.key) || [...event.key].length === 1
}

interface Typing {
  terminal: Terminal
  element: HTMLElement
  textarea: HTMLTextAreaElement
  control: ControlKey
}

class PhoneTyping {
  private before: string | null = null
  private composingFrom: string | null = null
  private readonly typing: Typing

  constructor(typing: Typing) {
    this.typing = typing
  }

  readonly keepFilled = (): void => {
    const { textarea } = this.typing
    const composing = this.composingFrom !== null
    const filled = textarea.value.startsWith(ENOUGH_FILLER)
    const ready = composing || filled
    if (!ready) forgetTyped(textarea)
  }

  readonly beforeInput = (event: InputEvent): void => {
    if (PASTED.includes(event.inputType)) {
      event.preventDefault()
      return this.paste(event.dataTransfer?.getData('text/plain') ?? event.data ?? '')
    }
    if (this.composingFrom !== null) return
    this.keepFilled()
    this.before = this.typing.textarea.value
  }

  readonly input = (event: InputEvent): void => {
    event.stopPropagation()
    const { before } = this
    if (this.composingFrom !== null || before === null) return
    this.before = null
    this.send(before, event.inputType)
  }

  readonly compositionStart = (event: Event): void => {
    event.stopPropagation()
    this.keepFilled()
    this.composingFrom = this.typing.textarea.value
  }

  readonly compositionUpdate = (event: CompositionEvent): void => {
    event.stopPropagation()
    this.preview(event.data)
  }

  readonly compositionEnd = (event: Event): void => {
    event.stopPropagation()
    const from = this.composingFrom
    this.composingFrom = null
    this.before = null
    this.preview('')
    if (from !== null) this.send(from, 'insertFromComposition')
  }

  readonly pasteEvent = (event: ClipboardEvent): void => {
    event.stopPropagation()
    event.preventDefault()
    this.paste(event.clipboardData?.getData('text/plain') ?? '')
  }

  readonly keyTakenByTerminal = (): void => {
    this.takeControl()
    forgetTyped(this.typing.textarea)
  }

  private paste(text: string): void {
    this.typing.terminal.paste(text)
    forgetTyped(this.typing.textarea)
  }

  private takeControl(): boolean {
    const held = this.typing.control.isHeld()
    if (held) this.typing.control.release()
    return held
  }

  private send(before: string, inputType: string): void {
    const { erased, added } = typedChange(before, this.typing.textarea.value)
    if (erased === 0 && added === '') return
    const control = this.takeControl()
    const unseen = added === '' && FILLER.startsWith(before)
    const erase = (unseen && ERASES_UNSEEN[inputType]) || DELETE.repeat(erased)
    const [first = '', ...rest] = added
    const chord = control ? ctrlChord(first) : null
    if (chord !== null) return this.leaveLine(erase + chord + rest.join(''))
    if (added.includes(NEWLINE)) return this.sendLines(erase, added)
    this.type(erase + added)
  }

  private sendLines(erase: string, added: string): void {
    if (added === NEWLINE) return this.leaveLine(erase + RETURN)
    this.type(erase)
    this.paste(added)
  }

  private leaveLine(data: string): void {
    this.type(data)
    forgetTyped(this.typing.textarea)
  }

  private type(data: string): void {
    if (data !== '') this.typing.terminal.input(data, true)
  }

  private preview(text: string): void {
    const { terminal, element } = this.typing
    const view = element.querySelector<HTMLElement>(PREVIEW)
    const screen = element.querySelector<HTMLElement>('.xterm-screen')
    if (!view || !screen) return
    const cellHeight = screen.clientHeight / terminal.rows
    const { cursorX, cursorY } = terminal.buffer.active
    view.textContent = text
    view.classList.toggle(SHOWN, text !== '')
    Object.assign(view.style, {
      left: `${(cursorX * screen.clientWidth) / terminal.cols}px`,
      top: `${cursorY * cellHeight}px`,
      lineHeight: `${cellHeight}px`,
      fontFamily: terminal.options.fontFamily,
      fontSize: `${terminal.options.fontSize}px`,
    })
  }
}

function listen(element: HTMLElement, typing: PhoneTyping): () => void {
  const listeners = new AbortController()
  const options = { capture: true, signal: listeners.signal }
  element.addEventListener('focusin', typing.keepFilled, options)
  element.addEventListener('keydown', typing.keepFilled, options)
  element.addEventListener('beforeinput', typing.beforeInput, options)
  element.addEventListener('input', (event) => typing.input(event as InputEvent), options)
  element.addEventListener('compositionstart', typing.compositionStart, options)
  element.addEventListener('compositionupdate', typing.compositionUpdate, options)
  element.addEventListener('compositionend', typing.compositionEnd, options)
  element.addEventListener('paste', typing.pasteEvent, options)
  return () => listeners.abort()
}

export function followPhoneTyping(terminal: Terminal, control: ControlKey): () => void {
  const { element, textarea } = terminal
  if (!element || !textarea) return () => {}
  Object.assign(textarea.style, { minWidth: IME_MIN_SIZE, minHeight: IME_MIN_SIZE })
  const typing = new PhoneTyping({ terminal, element, textarea, control })
  const keys = terminal.onKey(typing.keyTakenByTerminal)
  const stop = listen(element, typing)
  return () => {
    stop()
    keys.dispose()
  }
}
