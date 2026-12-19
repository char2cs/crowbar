import { Fragment, useEffect, useRef, type ReactNode } from 'react'
import { FileExplorerIcon } from '@/features/file-explorer/components/file-explorer-icon'
<<<<<<< HEAD:app/panes/src/features/agent/composer/composer-slash-picker.tsx
import { commandGroup } from '@/features/agent/hooks/input/use-slash-catalog'
import { positioned } from '@/features/agent/composer/handle/positioned'
import type { PickerItem } from '@/features/agent/composer/draft/stash/picker-item'
import { cn } from '@/lib/styling/class-names'
=======
import { commandGroup } from '@/features/agent/hooks/input/use-slash-catalog'
import { positioned } from '@/features/agent/composer/handle/positioned'
import type { PickerItem } from '@/features/agent/composer/draft/stash/picker-item'
import { cn } from '@/lib/styling/class-names'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/draft/stash/composer-slash-picker.tsx

const GROUPS = ['Commands', 'Runs in the terminal', 'Skills']
const FILE_ICON_SIZE = 14
const SKILL_KIND = 'skill'
const SELECTED_ROW = '[aria-selected="true"]'
const NEAREST = { block: 'nearest' } as const

interface ComposerSlashPickerProps {
  variant?: 'commands' | 'files'
  items: PickerItem[]
  selected: number
  query?: string
  scope?: string
  total?: number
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

const groupOf = (item: PickerItem) => commandGroup({ kind: item.kind, terminal: item.terminal })

const opensGroup = (items: PickerItem[], index: number) =>
  index === 0 || groupOf(items[index]) !== groupOf(items[index - 1])

interface ListProps {
  items: PickerItem[]
  selected: number
  query: string
  files: boolean
  onSelect: (item: PickerItem) => void
}

function PickerRow({
  item,
  on,
  query,
  files,
  onSelect,
}: Omit<ListProps, 'items' | 'selected'> & { item: PickerItem; on: boolean }) {
  return (
    <button
      type="button"
      role="option"
      aria-selected={on}
      className={cn('row', on && 'on', !files && 'two')}
      onMouseDown={(event) => event.preventDefault()}
      onClick={() => onSelect(item)}
    >
      {files ? (
        <FileRow item={item} query={query} />
      ) : (
        <CommandRow item={item} on={on} query={query} />
      )}
    </button>
  )
}

function PickerList({ items, selected, query, files, onSelect }: ListProps) {
  return (
    <div className="list">
      {items.map((item, index) => (
        <Fragment key={item.id}>
          {!files && opensGroup(items, index) && <div className="gh">{GROUPS[groupOf(item)]}</div>}
          <PickerRow
            item={item}
            on={index === selected}
            query={query}
            files={files}
            onSelect={onSelect}
          />
        </Fragment>
      ))}
    </div>
  )
}

function PickerFooter({ files, count, total }: { files: boolean; count: number; total: number }) {
  const summary = files
    ? `${count} ${count === 1 ? 'match' : 'matches'}`
    : `${count} of ${total} commands`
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
        {files ? 'mention' : 'run'}
      </span>
      {files ? (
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

export function ComposerSlashPicker({
  variant = 'commands',
  items,
  selected,
  query = '',
  total,
  scope,
  onSelect,
}: ComposerSlashPickerProps) {
  const listRef = useRef<HTMLDivElement>(null)
  useEffect(() => {
    listRef.current?.querySelector<HTMLElement>(SELECTED_ROW)?.scrollIntoView(NEAREST)
  }, [selected])

  if (items.length === 0) return null
  const files = variant === 'files'
  return (
    <div
      ref={listRef}
      className="slash"
      id="agent-skill-picker"
      role="listbox"
      aria-label={files ? 'Files' : 'Commands'}
    >
      {files && <div className="gh">{scope ? `Files in ${scope}` : 'Files'}</div>}
      <PickerList
        items={items}
        selected={selected}
        query={query}
        files={files}
        onSelect={onSelect}
      />
      <PickerFooter files={files} count={items.length} total={total ?? items.length} />
    </div>
  )
}
