import type {
  IBuffer,
  IBufferCell,
  IBufferLine,
  IDisposable,
  ILink,
  ILinkProvider,
  Terminal,
} from '@xterm/xterm'
import { revealInEditor } from '@/features/editor/lib/buffer/reveal'
import { documentForPath } from '@/features/editor/documents/registry/document-for-path'
import { workspaceRootPath } from '@/lib/workspace/resolve-root-path'
import { toast } from '@/features/window/stores/notice/toast-store'
import { IS_MAC } from '@/lib/bridge/platform'
import { useTerminalStore } from '../../stores/terminal-store'
import { showTerminalUrlMenu } from './terminal-url-menu'
import type { TerminalLinksOptions } from './terminal-links-options'
import type { TerminalView } from '../session/terminal-view'

const LINK_KIND = { url: 'url', file: 'file' } as const

type LinkToken =
  | { kind: typeof LINK_KIND.url; text: string; start: number; end: number }
  | {
      kind: typeof LINK_KIND.file
      text: string
      path: string
      line?: number
      start: number
      end: number
    }

const URL_RE = /(https?|HTTPS?):[/]{2}[^\s"'!*(){}|\\^<>`]*[^\s"':,.!?{}|\\^~[\]`()<>]/g

const FILE_LINK_RE =
  /(?:^|[\s"'`([<])((?:~\/|\.{1,2}\/|\/)?[\w.@+~-]+(?:\/[\w.@+~-]+)+\/?|\/[\w.@+~-]+)((?::\d+){1,2})?/g

const TRAILING_DOTS_RE = /\.+$/

const MAX_WALK_CELLS = 2048

function isUrl(text: string): boolean {
  try {
    const url = new URL(text)
    const auth = url.username ? `${url.username}${url.password ? `:${url.password}` : ''}@` : ''
    return text.toLowerCase().startsWith(`${url.protocol}//${auth}${url.host}`.toLowerCase())
  } catch {
    return false
  }
}

const ADDRESS_RUN_RE = /(?:[a-zA-Z][a-zA-Z0-9+.-]*:\/\/|(?<=^|[\s"'`([<])www\.)\S*/g

function tokenizeLinks(text: string): LinkToken[] {
  const urls: LinkToken[] = []
  for (const m of text.matchAll(URL_RE)) {
    if (!isUrl(m[0])) continue
    urls.push({ kind: LINK_KIND.url, text: m[0], start: m.index, end: m.index + m[0].length })
  }
  const addressRuns = [...text.matchAll(ADDRESS_RUN_RE)].map((m) => ({
    start: m.index,
    end: m.index + m[0].length,
  }))
  const files: LinkToken[] = []
  for (const m of text.matchAll(FILE_LINK_RE)) {
    const path = m[1].replace(TRAILING_DOTS_RE, '')
    if (!path) continue
    const suffix = m[2] ?? ''
    const start = m.index + m[0].indexOf(m[1])
    const end = start + path.length + suffix.length
    if (addressRuns.some((run) => run.start <= start && start < run.end)) continue
    const line = suffix ? Number(suffix.slice(1).split(':')[0]) : undefined
    files.push({ kind: LINK_KIND.file, text: path + suffix, path, line, start, end })
  }
  return [...urls, ...files]
}

function applySegment(parts: string[], seg: string): string[] {
  if (seg === '' || seg === '.') return parts
  if (seg !== '..') return [...parts, seg]
  return parts.length > 1 ? parts.slice(0, -1) : parts
}

function resolveFileLinkPath(path: string, root: string | undefined): string | null {
  if (path.startsWith('~')) return null
  if (path.startsWith('/')) return path
  if (!root || !root.startsWith('/')) return null
  return path.split('/').reduce(applySegment, root.split('/')).join('/')
}

interface CellRef {
  x: number
  y: number
  width: number
}

interface LogicalLine {
  text: string
  cells: CellRef[]
}

interface CellRead {
  x: number
  width: number
  chars: string
}

interface RowSpan {
  top: number
  rows: IBufferLine[]
}

function collectAbove(buffer: IBuffer, span: RowSpan, walked: number): RowSpan {
  const wrapped = span.rows[0].isWrapped && walked < MAX_WALK_CELLS
  const above = wrapped ? buffer.getLine(span.top - 1) : undefined
  if (!above) return span
  const grown = { top: span.top - 1, rows: [above, ...span.rows] }
  return collectAbove(buffer, grown, walked + above.length)
}

function collectBelow(buffer: IBuffer, span: RowSpan, walked: number): RowSpan {
  const below = walked < MAX_WALK_CELLS ? buffer.getLine(span.top + span.rows.length) : undefined
  if (!below?.isWrapped) return span
  const grown = { top: span.top, rows: [...span.rows, below] }
  return collectBelow(buffer, grown, walked + below.length)
}

function logicalRows(buffer: IBuffer, y: number): RowSpan | undefined {
  const hovered = buffer.getLine(y)
  if (!hovered) return undefined
  const upper = collectAbove(buffer, { top: y, rows: [hovered] }, 0)
  return collectBelow(buffer, upper, 0)
}

function readCell(row: IBufferLine, x: number, cell: IBufferCell): CellRead | null {
  if (!row.getCell(x, cell)) return null
  return { x, width: cell.getWidth(), chars: cell.getChars() }
}

function appendRead(line: LogicalLine, read: CellRead, y: number): void {
  const ref = { x: read.x, y, width: read.width }
  const text = read.chars === '' ? ' ' : read.chars
  line.text += text
  line.cells.push(...Array.from({ length: text.length }, () => ({ ...ref })))
}

function appendRow(line: LogicalLine, row: IBufferLine, y: number, cell: IBufferCell): void {
  const reads = Array.from({ length: row.length }, (_, x) => readCell(row, x, cell))
  const visible = reads.filter((read): read is CellRead => read !== null && read.width !== 0)
  const filledEnd = visible.reduce((end, read, i) => (read.chars === '' ? end : i + 1), 0)
  visible.slice(0, filledEnd).forEach((read) => appendRead(line, read, y))
}

function readLogicalLine(buffer: IBuffer, y: number): LogicalLine | undefined {
  const found = logicalRows(buffer, y)
  if (!found) return undefined
  const line: LogicalLine = { text: '', cells: [] }
  const cell = buffer.getNullCell()
  found.rows.forEach((row, i) => appendRow(line, row, found.top + i, cell))
  return line
}

function rangeOf(cells: CellRef[], token: LinkToken): ILink['range'] {
  const first = cells[token.start]
  const last = cells[token.end - 1]
  return {
    start: { x: first.x + 1, y: first.y + 1 },
    end: { x: last.x + last.width, y: last.y + 1 },
  }
}

function isPrimaryModifier(event: { metaKey: boolean; ctrlKey: boolean }): boolean {
  return IS_MAC ? event.metaKey : event.ctrlKey
}

function activate(token: LinkToken, event: MouseEvent, options: TerminalLinksOptions): void {
  if (!isPrimaryModifier(event)) return
  if (token.kind === LINK_KIND.url) {
    options.onUrl(token.text, { x: event.clientX, y: event.clientY })
    return
  }
  const resolved = resolveFileLinkPath(token.path, options.getRoot())
  if (!resolved) return options.onUnresolved?.(token.text)
  options.openFile(resolved, token.line)
}

const MODIFIER_EVENTS = ['keydown', 'keyup', 'mousemove'] as const

class ModifierTracker {
  private held = false
  private hovered: ILink | null = null

  constructor(private readonly element: HTMLElement | undefined) {
    for (const type of MODIFIER_EVENTS) element?.addEventListener(type, this.onModifierEvent)
    window.addEventListener('blur', this.onBlur)
  }

  decorations(): { underline: boolean; pointerCursor: boolean } {
    return { underline: this.held, pointerCursor: this.held }
  }

  hover(link: ILink, event: MouseEvent): void {
    this.hovered = link
    this.held = isPrimaryModifier(event)
    this.paint()
  }

  leave(link: ILink): void {
    if (this.hovered === link) this.hovered = null
  }

  dispose(): void {
    for (const type of MODIFIER_EVENTS)
      this.element?.removeEventListener(type, this.onModifierEvent)
    window.removeEventListener('blur', this.onBlur)
  }

  private readonly onModifierEvent = (event: KeyboardEvent | MouseEvent) => {
    this.held = isPrimaryModifier(event)
    this.paint()
  }

  private readonly onBlur = () => {
    this.held = false
    this.paint()
  }

  private paint(): void {
    if (!this.hovered?.decorations) return
    this.hovered.decorations.underline = this.held
    this.hovered.decorations.pointerCursor = this.held
  }
}

interface LinkContext {
  terminal: Pick<Terminal, 'buffer'>
  modifier: ModifierTracker
  options: TerminalLinksOptions
}

function makeLink(token: LinkToken, range: ILink['range'], context: LinkContext): ILink {
  const { modifier, options } = context
  const link: ILink = {
    text: token.text,
    range,
    decorations: modifier.decorations(),
    activate: (event) => activate(token, event, options),
    hover: (event) => modifier.hover(link, event),
    leave: () => modifier.leave(link),
  }
  return link
}

function linksOnRow(line: LogicalLine, row: number, context: LinkContext): ILink[] {
  return tokenizeLinks(line.text).flatMap((token) => {
    const range = rangeOf(line.cells, token)
    return range.start.y <= row && range.end.y >= row ? [makeLink(token, range, context)] : []
  })
}

function provideLinks(
  context: LinkContext,
  row: number,
  callback: (links: ILink[] | undefined) => void,
): void {
  const line = readLogicalLine(context.terminal.buffer.active, row - 1)
  const links = line ? linksOnRow(line, row, context) : []
  callback(links.length > 0 ? links : undefined)
}

function activateUrl(event: MouseEvent, url: string, options: TerminalLinksOptions): void {
  if (isPrimaryModifier(event)) options.onUrl(url, { x: event.clientX, y: event.clientY })
}

export function registerTerminalLinks(
  terminal: Pick<Terminal, 'buffer' | 'registerLinkProvider' | 'element' | 'options'>,
  options: TerminalLinksOptions,
): IDisposable {
  const modifier = new ModifierTracker(terminal.element)
  const context: LinkContext = { terminal, modifier, options }
  terminal.options.linkHandler = { activate: (event, url) => activateUrl(event, url, options) }
  const provider: ILinkProvider = {
    provideLinks: (row, callback) => provideLinks(context, row, callback),
  }
  const registration = terminal.registerLinkProvider(provider)
  const dispose = () => {
    registration.dispose()
    modifier.dispose()
    terminal.options.linkHandler = null
  }
  return { dispose }
}

type ViewGetter = () => Partial<TerminalView>

function resolveRoot(getSessionId: () => string, getView: ViewGetter): string | undefined {
  const cwd = useTerminalStore.getState().getSession(getSessionId())?.currentDirectory
  if (cwd?.startsWith('/')) return cwd
  const { workspaceId } = getView()
  return workspaceId ? workspaceRootPath(workspaceId) : undefined
}

function openLinkedFile(
  absolutePath: string,
  line: number | undefined,
  view: Partial<TerminalView>,
): void {
  const doc = documentForPath(absolutePath, view.workspaceId)
  if (!doc) {
    toast.error('Cannot open file', `${absolutePath} is outside the current workspace.`)
    return
  }
  const position = line ? { line: line - 1, character: 0 } : undefined
  void revealInEditor({ doc, position })
}

function openLinkedUrl(
  url: string,
  position: { x: number; y: number },
  view: Partial<TerminalView>,
): void {
  const { workspaceId, paneId } = view
  if (workspaceId) void showTerminalUrlMenu(url, position, { workspaceId, paneId })
}

function reportUnresolved(candidateText: string): void {
  toast.error('Cannot open file', `Could not resolve ${candidateText} to a path.`)
}

export function terminalLinksFor(
  getSessionId: () => string,
  getView: ViewGetter,
): TerminalLinksOptions {
  return {
    getRoot: () => resolveRoot(getSessionId, getView),
    openFile: (absolutePath, line) => openLinkedFile(absolutePath, line, getView()),
    onUrl: (url, position) => openLinkedUrl(url, position, getView()),
    onUnresolved: reportUnresolved,
  }
}
