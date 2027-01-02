import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { ComposerSlashPicker } from '@/features/agent/composer/draft/stash/composer-slash-picker'
import type { PickerItem } from '@/features/agent/composer/draft/stash/picker-item'

const compact: PickerItem = {
  id: 'b-compact',
  insertText: '/compact ',
  description: 'Summarise',
  kind: 'builtin',
}
const help: PickerItem = {
  id: 'b-help',
  insertText: '/help ',
  description: 'Show help',
  kind: 'builtin',
  terminal: true,
}
const review: PickerItem = {
  id: 's-review',
  insertText: '/code-review:code-review ',
  description: 'Review a pull request',
  kind: 'skill',
}

describe('ComposerSlashPicker commands', () => {
  it('shows nothing at all when nothing matches', () => {
    render(<ComposerSlashPicker items={[]} selected={0} onSelect={() => {}} />)

    expect(screen.queryByRole('listbox')).not.toBeInTheDocument()
  })

  it('groups commands, terminal-only commands and skills under their labels', () => {
    render(
      <ComposerSlashPicker
        items={[compact, help, review]}
        selected={0}
        total={31}
        onSelect={() => {}}
      />,
    )

    const listbox = screen.getByRole('listbox')
    const labels = [...listbox.querySelectorAll('.gh')].map((el) => el.textContent)
    expect(labels).toEqual(['Commands', 'Runs in the terminal', 'Skills'])
    expect(listbox).toHaveTextContent('3 of 31 commands')
  })

  it('underlines what was typed and marks the selected row with its key', () => {
    render(
      <ComposerSlashPicker items={[compact, help]} selected={0} query="co" onSelect={() => {}} />,
    )

    const [first, second] = screen.getAllByRole('option')
    expect(first.querySelector('u')).toHaveTextContent('co')
    expect(first).toHaveTextContent('↵')
    expect(second).not.toHaveTextContent('↵')
  })

  it('picks the clicked command', () => {
    const onSelect = vi.fn()
    render(<ComposerSlashPicker items={[compact, help]} selected={0} onSelect={onSelect} />)

    fireEvent.click(screen.getByRole('option', { name: /\/help/ }))

    expect(onSelect).toHaveBeenCalledWith(help)
  })
})

describe('ComposerSlashPicker threads', () => {
  const thread = (id: string, name: string, space: string): PickerItem => ({
    id: `thread:${id}`,
    insertText: name,
    description: '',
    threadId: id,
    group: `Threads in ${space}`,
  })
  const file: PickerItem = { id: 'a.ts', insertText: '@a.ts ', description: '', name: 'a.ts' }
  const threads = [thread('t2', 'Ledger', 'Shop'), thread('t3', 'Main page', 'Site')]
  const NOTE = 'The agent can read the thread you mention.'

  it.each([
    ['files', [file, ...threads], ['Files', 'Threads in Shop', 'Threads in Site']],
    ['threads', threads, ['Threads in Shop', 'Threads in Site']],
  ] as const)(
    'lists %s by where they are and says what a mention means',
    (variant, items, heads) => {
      render(
        <ComposerSlashPicker
          variant={variant}
          items={[...items]}
          selected={0}
          onSelect={() => {}}
        />,
      )
      const listbox = screen.getByRole('listbox')
      expect([...listbox.querySelectorAll('.gh')].map((el) => el.textContent)).toEqual(heads)
      expect(listbox).toHaveTextContent(NOTE)
      expect(screen.queryByText('open folder') !== null).toBe(variant === 'files')
    },
  )

  it('does not speak of threads over files alone', () => {
    render(<ComposerSlashPicker variant="files" items={[file]} selected={0} onSelect={() => {}} />)
    expect(screen.queryByText(NOTE)).not.toBeInTheDocument()
  })

  it('says so when no thread is found', () => {
    render(<ComposerSlashPicker variant="threads" items={[]} selected={0} onSelect={() => {}} />)
    expect(screen.getByRole('status')).toHaveTextContent('No other thread found on this computer.')
  })
})

describe('ComposerSlashPicker files', () => {
  const file: PickerItem = {
    id: 'pricing/total.go',
    insertText: '@pricing/total.go ',
    description: '',
    name: 'total.go',
    dir: 'pricing/',
    isDir: false,
  }
  const folder: PickerItem = {
    id: 'web/totals',
    insertText: '@web/totals/',
    description: 'Folder',
    name: 'totals',
    dir: 'web/',
    isDir: true,
  }

  it('lists each match with its folder, tags a folder, and counts the matches', () => {
    render(
      <ComposerSlashPicker
        variant="files"
        items={[file, folder]}
        selected={0}
        query="tot"
        onSelect={() => {}}
      />,
    )

    const [first, second] = screen.getAllByRole('option')
    expect(first).toHaveTextContent('total.gopricing/')
    expect(first.querySelector('u')).toHaveTextContent('tot')
    expect(second).toHaveTextContent('totals/web/Folder')
    expect(screen.getByRole('listbox')).toHaveTextContent('2 matches')
  })

  it.each(['checkout', 'workspace'])('names what the files are of: %s', (scope) => {
    render(
      <ComposerSlashPicker
        variant="files"
        scope={scope}
        items={[file]}
        selected={0}
        onSelect={() => {}}
      />,
    )

    expect(screen.getByText(`Files in ${scope}`)).toBeInTheDocument()
  })
})
