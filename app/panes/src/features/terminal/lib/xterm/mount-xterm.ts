import { Terminal, type ITerminalOptions } from '@xterm/xterm'
import { createTerminalAddons } from '../../hooks/addon/use-terminal-addons'
import { registerTerminalLinks } from '../link/terminal-links'
import type { TerminalLinksOptions } from '../link/terminal-links-options'
import type { MountedXterm } from './mounted-xterm'
import { resolveKeyOverride } from '../input/terminal-key-overrides'
import { installInputTapeGlobal, observeInputEvents } from '../tape/input-tape'
import type { ControlKey } from '../input/control-key'
import { followPhoneTyping, forgetTyped, isTypedByKeyboard } from '../input/phone-typing'
import { isPhone } from '@/lib/shell/platform'

const KEEPS_SPACES = 'pre'

interface MountXtermDeps {
  write: (data: string, origin: string) => void
  links: TerminalLinksOptions
  control: ControlKey
}

function linuxClipboardKey(event: KeyboardEvent, terminal: Terminal): boolean {
  const chord = event.ctrlKey && event.shiftKey && !event.metaKey && !event.altKey
  if (!chord) return false
  if (event.code === 'KeyV') return true
  if (event.code !== 'KeyC') return false
  event.preventDefault()
  if (event.type === 'keydown' && terminal.hasSelection()) document.execCommand('copy')
  return true
}

function sendOverride(event: KeyboardEvent, override: string, deps: MountXtermDeps): false {
  event.preventDefault()
  if (isPhone() && event.target instanceof HTMLTextAreaElement) forgetTyped(event.target)
  deps.write(override, 'modifier-enter-override')
  return false
}

function customKeyHandler(terminal: Terminal, deps: MountXtermDeps) {
  const touch = isPhone()
  return (event: KeyboardEvent): boolean => {
    const override = resolveKeyOverride(event)
    if (override !== null) return sendOverride(event, override, deps)
    const left = linuxClipboardKey(event, terminal) || (touch && isTypedByKeyboard(event))
    if (left) return false
    return !event.metaKey
  }
}

function followReplacements(
  textarea: HTMLTextAreaElement,
  write: MountXtermDeps['write'],
): () => void {
  const onBeforeInput = (event: InputEvent) => {
    if (event.inputType !== 'insertReplacementText' && event.inputType !== 'insertFromDrop') return
    const text = event.dataTransfer?.getData('text/plain') ?? event.data
    if (!text) return
    event.preventDefault()
    write(text, `beforeinput:${event.inputType}`)
  }
  textarea.addEventListener('beforeinput', onBeforeInput)
  return () => textarea.removeEventListener('beforeinput', onBeforeInput)
}

function watchTextarea(terminal: Terminal, deps: MountXtermDeps): () => void {
  const { element, textarea } = terminal
  if (!element || !textarea) return () => {}
  textarea.spellcheck = false
  textarea.style.whiteSpace = KEEPS_SPACES
  installInputTapeGlobal()
  const touch = isPhone()
  const stopObserving = observeInputEvents(touch ? element : textarea)
  const stopTyping = touch
    ? followPhoneTyping(terminal, deps.control)
    : followReplacements(textarea, deps.write)
  return () => {
    stopTyping()
    stopObserving()
  }
}

export function mountXterm(
  container: HTMLElement,
  options: ITerminalOptions,
  deps: MountXtermDeps,
): MountedXterm {
  const releases: Array<() => void> = []
  const dispose = () => {
    for (const release of releases.splice(0).reverse()) release()
  }
  try {
    const terminal = new Terminal({ ...options, allowProposedApi: true })
    releases.push(() => terminal.dispose())
    const addons = createTerminalAddons(terminal)
    terminal.open(container)
    terminal.attachCustomKeyEventHandler(customKeyHandler(terminal, deps))
    releases.push(watchTextarea(terminal, deps))
    const links = registerTerminalLinks(terminal, deps.links)
    releases.push(() => links.dispose())
    terminal.unicode.activeVersion = '11'
    return { terminal, addons, dispose }
  } catch (error) {
    dispose()
    throw error
  }
}
