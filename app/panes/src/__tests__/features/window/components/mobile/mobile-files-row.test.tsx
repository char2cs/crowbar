import { fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { MobileFilesRow } from '@/features/window/components/mobile/mobile-files-row'

const posted = vi.fn()

beforeEach(() => {
  posted.mockClear()
  ;(window as unknown as { webkit: unknown }).webkit = {
    messageHandlers: { files: { postMessage: posted } },
  }
})

const row = (entry: { isDir: boolean }) => ({
  file: { name: 'x', path: '/r/x', ...entry },
  depth: 1,
  isExpanded: false,
})

describe('MobileFilesRow', () => {
  it.each([
    { kind: 'folder', isDir: true, type: 'toggleDir' },
    { kind: 'file', isDir: false, type: 'openFile' },
  ])('asks the shell to act on a tapped $kind', ({ isDir, type }) => {
    render(
      <MobileFilesRow row={row({ isDir })} previousDepth={0} nextDepth={0} activePath={null} />,
    )
    fireEvent.click(screen.getByRole('treeitem'))
    expect(posted).toHaveBeenCalledWith({ type, path: '/r/x' })
  })

  it.each([
    { name: 'the open file', activePath: '/r/x', selected: 'true' },
    { name: 'another file', activePath: '/r/y', selected: 'false' },
  ])('marks $name', ({ activePath, selected }) => {
    render(
      <MobileFilesRow
        row={row({ isDir: false })}
        previousDepth={0}
        nextDepth={0}
        activePath={activePath}
      />,
    )
    expect(screen.getByRole('treeitem')).toHaveAttribute('aria-selected', selected)
  })

  it.each([
    { tone: 'warning', letter: 'M', label: 'Modified' },
    { tone: 'positive', letter: 'A', label: 'Added' },
    { tone: 'positive', letter: 'U', label: 'Untracked' },
    { tone: 'negative', letter: 'D', label: 'Deleted' },
    { tone: 'accent', letter: 'R', label: 'Renamed' },
  ])('draws $label as its letter', ({ tone, letter, label }) => {
    const given = row({ isDir: false })
    render(
      <MobileFilesRow
        row={{ ...given, file: { ...given.file, git: { letter, tone } } }}
        previousDepth={0}
        nextDepth={0}
        activePath={null}
      />,
    )
    expect(screen.getByLabelText(label)).toHaveTextContent(letter)
  })

  it('draws no letter for an unmarked file', () => {
    render(
      <MobileFilesRow
        row={row({ isDir: false })}
        previousDepth={0}
        nextDepth={0}
        activePath={null}
      />,
    )
    expect(screen.getByRole('treeitem')).toHaveTextContent(/^x$/)
  })
})
