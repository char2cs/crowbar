import { Fragment, useEffect, useRef, type ReactNode } from 'react'
import { ChatsCircleIcon } from '@phosphor-icons/react'
import { FileExplorerIcon } from '@/features/file-explorer/components/file-explorer-icon'
import { commandGroup } from '@/features/agent/hooks/prompt-assist/use-slash-catalog'
import { positioned } from '@/features/agent/composer/positioned'
import type { PickerItem } from '@/features/agent/composer/draft/stash/picker-item'
import { cn } from '@/lib/styling/class-names'

const GROUPS = ['Commands', 'Runs in the terminal', 'Skills']
const FILE_ICON_SIZE = 14
const NOTE_CLASS = 'tnote'
const THREAD_NOTE = 'The agent can read the thread you mention.'
const NO_THREADS = 'No other thread found on this computer.'
const SKILL_KIND = 'skill'
const SELECTED_ROW = '[aria-selected="true"]'
const NEAREST = { block: 'nearest' } as const

const COMMANDS = 'commands'

type Variant = typeof COMMANDS | 'files' | 'threads'

interface ComposerSlashPickerProps {
  variant?: Variant
  items: PickerItem[]
  selected: number
  query?: string
  scope?: string
  total?: number
  note?: string
  onSelect: (item: PickerItem) => void
}

function markedSlice(slice: string, start: number, mark: { at: number; query: string }) {
  const { at, query } = mark
  const hit = at >= 0 && start >= at && start < at + query.length
  return hit ? <u>{slice}</u> : slice
}

function marked(text: string, query: string, through = 0): ReactNode {
  const at = query ? text.toLowerCase().indexOf(query.toLowerCase()) : -1
  const edges =
    at >= 0 ? [0, through, at, at + query.length, text.length] : [0, through, text.length]
  const cuts = [...new Set(edges)].sort((a, b) => a - b)
  return positioned(cuts.slice(0, -1)).map(({ position, item: start }) => {
    const node = markedSlice(text.slice(start, cuts[position + 1]), start, { at, query })
    if (start >= through) return <Fragment key={position}>{node}</Fragment>
    return (
      <span key={position} className="ns">
        {node}
      </span>
    )
  })
}

function CommandRow({ item, on, query }: { item: PickerItem; on: boolean; query: string }) {
  const text = item.insertText.trim()
  const skill = item.kind === SKILL_KIND
  const through = skill && text.includes(':') ? text.indexOf(':') + 1 : 0
  return (
    <>
      <span className={cn('c', skill && 'wide')}>
        {marked(text, query.replace(/^\//, ''), through)}
      </span>
      {item.description && <span className="d">{item.description}</span>}
      {on && <span className="k">↵</span>}
    </>
  )
}

function ThreadRow({ item, query }: { item: PickerItem; query: string }) {
  return (
    <>
      <span className="fi">
        <ChatsCircleIcon size={FILE_ICON_SIZE} />
      </span>
      <span className="fn tn">{marked(item.insertText, query)}</span>
    </>
  )
}

function MentionRow({ item, query }: { item: PickerItem; query: string }) {
  const Row = item.threadId ? ThreadRow : FileRow
  return <Row item={item} query={query} />
}

function FileRow({ item, query }: { item: PickerItem; query: string }) {
  const name = item.name ?? item.insertText
  return (
    <>
      <span className="fi">
        <FileExplorerIcon fileName={name} isDir={item.isDir} size={FILE_ICON_SIZE} />
      </span>
      <span className="fn">{marked(item.isDir ? `${name}/` : name, query)}</span>
      <span className="fp">{item.dir}</span>
      {item.isDir && <span className="tag">Folder</span>}
    </>
  )
}

const commandGroupOf = ({ kind, terminal }: PickerItem) => GROUPS[commandGroup({ kind, terminal })]
const mentionGroupOf = ({ group }: PickerItem) => group

function openedGroups(items: PickerItem[], variant: Variant): (string | undefined)[] {
  const groups = items.map(variant === COMMANDS ? commandGroupOf : mentionGroupOf)
  return groups.map((group, index) => (group === groups[index - 1] ? undefined : group))
}

interface ListProps {
  items: PickerItem[]
  selected: number
  query: string
  variant: Variant
  onSelect: (item: PickerItem) => void
}

function PickerRow({
  item,
  on,
  query,
  variant,
  onSelect,
}: Omit<ListProps, 'items' | 'selected'> & { item: PickerItem; on: boolean }) {
  const isCommand = variant === COMMANDS
  return (
    <button
      type="button"
      role="option"
      aria-selected={on}
      className={cn('row', on && 'on', isCommand && 'two')}
      onMouseDown={(event) => event.preventDefault()}
      onClick={() => onSelect(item)}
    >
      {isCommand ? (
        <CommandRow item={item} on={on} query={query} />
      ) : (
        <MentionRow item={item} query={query} />
      )}
    </button>
  )
}

function GroupHead({ name }: { name?: string }) {
  return name ? <div className="gh">{name}</div> : null
}

function PickerList({ items, selected, query, variant, onSelect }: ListProps) {
  const opened = openedGroups(items, variant)
  return (
    <div className="list">
      {items.map((item, index) => (
        <Fragment key={item.id}>
          <GroupHead name={opened[index]} />
          <PickerRow
            item={item}
            on={index === selected}
            query={query}
            variant={variant}
            onSelect={onSelect}
          />
        </Fragment>
      ))}
    </div>
  )
}

interface FooterProps {
  variant: Variant
  count: number
  total: number
}

function PickerFooter({ variant, count, total }: FooterProps) {
  const matches = `${count} ${count === 1 ? 'match' : 'matches'}`
  const summary = variant === COMMANDS ? `${count} of ${total} commands` : matches
  return (
    <div className="pf">
      <span>{summary}</span>
      <span className="grow" />
      <span>
        <kbd>↑</kbd>
        <kbd>↓</kbd>move
      </span>
      <span>
        <kbd>↵</kbd>
        {variant === COMMANDS ? 'run' : 'mention'}
      </span>
      {variant === 'files' ? (
        <span>
          <kbd>tab</kbd>open folder
        </span>
      ) : (
        <span>
          <kbd>esc</kbd>close
        </span>
      )}
    </div>
  )
}

function filesHead(items: PickerItem[], scope?: string): string | undefined {
  if (items.every(({ threadId }) => threadId)) return undefined
  return scope ? `Files in ${scope}` : 'Files'
}

function NoThreads() {
  return (
    <div className="slash" role="status">
      <p className={NOTE_CLASS}>{NO_THREADS}</p>
    </div>
  )
}

const LABELS = { [COMMANDS]: 'Commands', files: 'Files and threads', threads: 'Threads' }

export function ComposerSlashPicker({
  variant = COMMANDS,
  items,
  selected,
  query = '',
  total,
  scope,
  note,
  onSelect,
}: ComposerSlashPickerProps) {
  const listRef = useRef<HTMLDivElement>(null)
  useEffect(() => {
    listRef.current?.querySelector<HTMLElement>(SELECTED_ROW)?.scrollIntoView(NEAREST)
  }, [selected])

  if (items.length === 0) return variant === 'threads' ? <NoThreads /> : null
  const mentionsThreads = items.some(({ threadId }) => threadId)
  return (
    <div
      ref={listRef}
      className="slash"
      id="agent-skill-picker"
      role="listbox"
      aria-label={LABELS[variant]}
    >
      {mentionsThreads && <p className={NOTE_CLASS}>{THREAD_NOTE}</p>}
      {note && <p className={NOTE_CLASS}>{note}</p>}
      {variant !== COMMANDS && <GroupHead name={filesHead(items, scope)} />}
      <PickerList
        items={items}
        selected={selected}
        query={query}
        variant={variant}
        onSelect={onSelect}
      />
      <PickerFooter variant={variant} count={items.length} total={total ?? items.length} />
    </div>
  )
}
