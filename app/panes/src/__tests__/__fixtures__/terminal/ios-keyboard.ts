const BACKSPACE = 'Backspace'
const KEY_CODES: Record<string, number> = {
  Backspace: 8,
  Tab: 9,
  Enter: 13,
  Escape: 27,
  ArrowLeft: 37,
  ArrowUp: 38,
  ArrowRight: 39,
  ArrowDown: 40,
  ' ': 32,
  '-': 189,
}
const IME_KEY_CODE = 229
const segmenter = new Intl.Segmenter()

const graphemes = (text: string) => [...segmenter.segment(text)].map((part) => part.segment)

interface Selection {
  start: number
  end: number
}

function selectionOf(textarea: HTMLTextAreaElement): Selection {
  return { start: textarea.selectionStart, end: textarea.selectionEnd }
}

const NO_BREAK_SPACE = '\u00a0'

function asWebKitKeeps(textarea: HTMLTextAreaElement, text: string): string {
  const keepsSpaces = getComputedStyle(textarea).whiteSpace.startsWith('pre')
  if (keepsSpaces) return text
  return text.replaceAll(NO_BREAK_SPACE, ' ').replace(/ $/, NO_BREAK_SPACE)
}

function splice(textarea: HTMLTextAreaElement, { start, end }: Selection, data: string): void {
  const text = textarea.value.slice(0, start) + data + textarea.value.slice(end)
  textarea.value = asWebKitKeeps(textarea, text)
  textarea.setSelectionRange(start + data.length, start + data.length)
}

function keyEvent(type: string, key: string, init: KeyboardEventInit = {}): KeyboardEvent {
  const printable = graphemes(key).length === 1
  const keyCode = KEY_CODES[key] ?? (printable ? key.toUpperCase().charCodeAt(0) : 0)
  const charCode = type === 'keypress' ? key.charCodeAt(0) : 0
  return new KeyboardEvent(type, {
    key,
    keyCode,
    charCode,
    which: charCode || keyCode,
    bubbles: true,
    cancelable: true,
    composed: true,
    ...init,
  })
}

function inputEvent(type: string, inputType: string, data: string | null, composing = false) {
  return new InputEvent(type, {
    inputType,
    data,
    isComposing: composing,
    bubbles: true,
    cancelable: type === 'beforeinput',
    composed: true,
  })
}

function wordStart(text: string): number {
  return text.replace(/\S*\s*$/, '').length
}

export function iosKeyboard(textarea: HTMLTextAreaElement) {
  const edit = (inputType: string, data: string | null, range: () => Selection, text = data) => {
    const before = inputEvent('beforeinput', inputType, data)
    if (!textarea.dispatchEvent(before)) return
    splice(textarea, range(), text ?? '')
    textarea.dispatchEvent(inputEvent('input', inputType, data))
  }
  const insert = (text: string) => edit('insertText', text, () => selectionOf(textarea))
  const behind = () => {
    const { start, end } = selectionOf(textarea)
    if (start !== end) return { start, end }
    const last = graphemes(textarea.value.slice(0, start)).at(-1) ?? ''
    return { start: start - last.length, end }
  }
  const press = (key: string, init: KeyboardEventInit = {}) => {
    const allowed = textarea.dispatchEvent(keyEvent('keydown', key, init))
    const typed = graphemes(key).length === 1 && !init.ctrlKey && !init.metaKey && !init.altKey
    if (allowed && key === BACKSPACE && textarea.value !== '') {
      edit('deleteContentBackward', null, behind)
    }
    if (allowed && typed && textarea.dispatchEvent(keyEvent('keypress', key, init))) insert(key)
    textarea.dispatchEvent(keyEvent('keyup', key, init))
  }
  const replace = (old: string, next: string) => {
    const end = textarea.value.lastIndexOf(old) + old.length
    textarea.setSelectionRange(end - old.length, end)
    edit('insertReplacementText', null, () => selectionOf(textarea), next)
    textarea.setSelectionRange(textarea.value.length, textarea.value.length)
  }
  const eraseWord = () =>
    edit('deleteWordBackward', null, () => {
      const end = textarea.selectionStart
      return { start: wordStart(textarea.value.slice(0, end)), end }
    })
  const compose = (steps: string[], replaced = '') => {
    textarea.dispatchEvent(keyEvent('keydown', 'Unidentified', { keyCode: IME_KEY_CODE }))
    const end = textarea.value.length
    textarea.setSelectionRange(end - replaced.length, end)
    textarea.dispatchEvent(new CompositionEvent('compositionstart', { data: replaced }))
    let marked = { start: end - replaced.length, end }
    const mark = (inputType: string, data: string) => {
      textarea.dispatchEvent(inputEvent('beforeinput', inputType, data, true))
      textarea.dispatchEvent(new CompositionEvent('compositionupdate', { data }))
      splice(textarea, marked, data)
      marked = { start: marked.start, end: marked.start + data.length }
      textarea.dispatchEvent(inputEvent('input', inputType, data, true))
    }
    for (const step of steps.slice(0, -1)) mark('insertCompositionText', step)
    const final = steps.at(-1) ?? ''
    mark('deleteCompositionText', '')
    mark('insertFromComposition', final)
    textarea.dispatchEvent(new CompositionEvent('compositionend', { data: final }))
    textarea.dispatchEvent(keyEvent('keyup', 'Unidentified'))
  }
  const paste = (text: string) => {
    const event = new Event('paste', { bubbles: true, cancelable: true, composed: true })
    const clipboardData = { getData: () => text }
    Object.defineProperty(event, 'clipboardData', { value: clipboardData })
    if (textarea.dispatchEvent(event)) edit('insertFromPaste', text, () => selectionOf(textarea))
  }
  return {
    press,
    insert,
    replace,
    eraseWord,
    compose,
    paste,
    type: (text: string) => graphemes(text).forEach((key) => press(key)),
    erase: (times: number) => Array.from({ length: times }).forEach(() => press(BACKSPACE)),
    lineBreak: () => edit('insertLineBreak', null, () => selectionOf(textarea), '\n'),
  }
}

export function shellLine(sent: string, held = ''): string {
  const parts = graphemes(sent)
  return parts
    .reduce(
      (line, part) => (part === '\x7f' ? line.slice(0, -1) : [...line, part]),
      graphemes(held),
    )
    .join('')
}
