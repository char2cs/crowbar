import { Terminal, type ITerminalOptions } from '@xterm/xterm'
import { createTerminalAddons } from '../../hooks/addon/use-terminal-addons'
import { registerTerminalLinks } from '../link/terminal-links'
import type { TerminalLinksOptions } from '../link/terminal-links-options'
import type { MountedXterm } from './mounted-xterm'
import { resolveKeyOverride } from '../input/terminal-key-overrides'
import { installInputTapeGlobal, observeInputEvents } from '../tape/input-tape'

interface MountXtermDeps {
  write: (data: string, origin: string) => void
  links: TerminalLinksOptions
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
  deps.write(override, 'modifier-enter-override')
  return false
}

function customKeyHandler(terminal: Terminal, deps: MountXtermDeps) {
  return (event: KeyboardEvent): boolean => {
    const override = resolveKeyOverride(event)
    if (override !== null) return sendOverride(event, override, deps)
    if (linuxClipboardKey(event, terminal)) return false
    return !event.metaKey
  }
}

function watchTextarea(textarea: HTMLTextAreaElement, write: MountXtermDeps['write']): () => void {
  textarea.spellcheck = false
  installInputTapeGlobal()
  const stopObserving = observeInputEvents(textarea)
  const onBeforeInput = (event: InputEvent) => {
    if (event.inputType !== 'insertReplacementText' && event.inputType !== 'insertFromDrop') return
    const text = event.dataTransfer?.getData('text/plain') ?? event.data
    if (!text) return
    event.preventDefault()
    write(text, `beforeinput:${event.inputType}`)
  }
  textarea.addEventListener('beforeinput', onBeforeInput)
  return () => {
    textarea.removeEventListener('beforeinput', onBeforeInput)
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
    if (terminal.textarea) releases.push(watchTextarea(terminal.textarea, deps.write))
    const links = registerTerminalLinks(terminal, deps.links)
    releases.push(() => links.dispose())
    terminal.unicode.activeVersion = '11'
    return { terminal, addons, dispose }
  } catch (error) {
    dispose()
    throw error
  }
}
