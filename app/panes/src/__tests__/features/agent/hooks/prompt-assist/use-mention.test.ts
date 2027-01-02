import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useMention } from '@/features/agent/hooks/prompt-assist/use-mention'

import { resetOperations } from '@/__tests__/__fixtures__/daemon/operations'
import {
  projectDTO,
  resetEntities,
  seedHomeTree,
  seedProjects,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'

const fetchFileTree = vi.fn()

vi.mock('@/features/files/file-tree-api', () => ({
  fetchFileTree: (...args: unknown[]) => fetchFileTree(...args),
}))

const node = (path: string, isDir = false) => ({
  name: path.split('/').pop(),
  path,
  isDir,
  isDirectory: isDir,
  isFile: !isDir,
})

beforeEach(() => {
  resetEntities()
  resetOperations()
  fetchFileTree.mockReset()
  fetchFileTree.mockImplementation((_ws: string, dir?: string) =>
    Promise.resolve(
      dir === 'src'
        ? [node('src/lib', true), node('src/main.ts'), node('src/util.ts')]
        : [node('src', true), node('README.md')],
    ),
  )
})

describe('useMention', () => {
  it.each([
    ['src/ma', '@src/main.ts '],
    ['src/ut', '@src/util.ts '],
  ])(
    'lists the folder an @ path is in, narrowed by what follows its last slash (%s)',
    async (query, shown) => {
      const { result } = renderHook(() => useMention('ws1', 'c1'))

      act(() => result.current.noteQuery(query))

      await waitFor(() =>
        expect(result.current.items.map((item) => item.insertText)).toEqual([shown]),
      )
      expect(fetchFileTree).toHaveBeenCalledWith('ws1', 'src')
      expect(result.current.highlighted?.insertText).toBe(shown)
    },
  )

  it('opens the workspace root on a bare @ and keeps a folder open to go on typing', async () => {
    const { result } = renderHook(() => useMention('ws1', 'c1'))

    act(() => result.current.noteQuery(''))
    await waitFor(() => expect(result.current.items).toHaveLength(2))
    expect(fetchFileTree).toHaveBeenCalledWith('ws1', undefined)
    expect(result.current.items[0]!.insertText).toBe('@src/')

    act(() => result.current.move(1))
    expect(result.current.highlighted?.insertText).toBe('@README.md ')
  })

  it('closes when the caret leaves the @ path, and on Esc until the next @', async () => {
    const { result } = renderHook(() => useMention('ws1', 'c1'))

    act(() => result.current.noteQuery('src/'))
    await waitFor(() => expect(result.current.open).toBe(true))
    act(() => result.current.close())
    expect(result.current.open).toBe(false)
    act(() => result.current.noteQuery('src/m'))
    expect(result.current.open).toBe(false)

    act(() => result.current.noteQuery(null))
    act(() => result.current.noteQuery(''))
    expect(result.current.open).toBe(true)
  })
})

describe('useMention — threads', () => {
  const chat = (id: string, title: string) => ({ id, title, order: 0, repoId: '' })
  const drawn = (chatId = 't1') => renderHook(() => useMention('t1', chatId)).result

  beforeEach(() => {
    seedProjects([projectDTO({ id: 'p1', name: 'Shop' }), projectDTO({ id: 'p2', name: 'Site' })])
    seedHomeTree('p1', { chats: [chat('t1', 'This one'), chat('t2', 'Explain the ledger')] })
    seedHomeTree('p2', { chats: [chat('t3', 'Main page')] })
  })

  it.each([
    { name: 'a bare @', query: '', shown: ['src', 'README.md', 'Explain the ledger', 'Main page'] },
    { name: 'a word of a name', query: 'LEDG', shown: ['Explain the ledger'] },
    { name: 'a word of no name', query: 'nothing', shown: [] },
  ])('offers the files, then the other threads, on $name', async ({ query, shown }) => {
    const mention = drawn()
    act(() => mention.current.noteQuery(query))
    await waitFor(() => expect(mention.current.items.map(({ name }) => name)).toEqual(shown))
  })

  it('waits for the files, so that what is chosen first does not move', async () => {
    const mention = drawn()
    act(() => mention.current.noteQuery(''))
    expect(mention.current.items).toEqual([])
    await waitFor(() => expect(mention.current.items).toHaveLength(4))
  })

  it('offers only threads after Another thread, and hands on which one was picked', async () => {
    const mention = drawn()
    act(() => mention.current.offerThreads())
    act(() => mention.current.noteQuery(''))

    expect(mention.current.items.map(({ group }) => group)).toEqual([
      'Threads in Shop',
      'Threads in Site',
    ])
    expect(fetchFileTree).not.toHaveBeenCalled()
    let picked: unknown
    act(() => {
      picked = mention.current.accept(mention.current.items[0]!)
    })
    expect(picked).toEqual({ threadId: 't2', name: 'Explain the ledger' })
    expect(mention.current.open).toBe(false)

    act(() => mention.current.noteQuery(null))
    act(() => mention.current.noteQuery(''))
    await waitFor(() => expect(mention.current.items).toHaveLength(4))
  })
})
