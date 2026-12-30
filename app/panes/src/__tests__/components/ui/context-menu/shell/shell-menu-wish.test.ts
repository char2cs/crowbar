import { describe, expect, it } from 'vitest'
import { groupsOf, itemWith, menuWish } from '@/components/ui/context-menu/shell/shell-menu-wish'
import type { ShellMenuItem } from '@/components/ui/context-menu/shell/shell-menu-item'

const item = (id: string, more: Partial<ShellMenuItem> = {}): ShellMenuItem => ({
  id,
  label: id.toUpperCase(),
  onClick: () => undefined,
  ...more,
})
const LINE = item('line', { separator: true })
const SPLIT = item('split', { items: [item('left'), item('right')] })

describe('a menu of the page as a wish', () => {
  it.each<{ name: string; items: ShellMenuItem[]; groups: [string | undefined, string[]][] }>([
    { name: 'nothing', items: [], groups: [] },
    { name: 'one group', items: [item('a'), item('b')], groups: [[undefined, ['a', 'b']]] },
    {
      name: 'a group for each side of a line',
      items: [LINE, item('a'), LINE, LINE, item('b')],
      groups: [
        [undefined, ['a']],
        [undefined, ['b']],
      ],
    },
    {
      name: 'a named group for a submenu',
      items: [item('a'), SPLIT, item('b')],
      groups: [
        [undefined, ['a']],
        ['SPLIT', ['left', 'right']],
        [undefined, ['b']],
      ],
    },
  ])('has $name', ({ items, groups }) => {
    const drawn = groupsOf(items).map(({ title, entries }) => [title, entries.map(({ id }) => id)])
    expect(drawn).toEqual(groups)
  })

  it('says what cannot be picked', () => {
    const [group] = groupsOf([item('a', { disabled: true })])
    expect(group?.entries).toEqual([{ id: 'a', title: 'A', role: 'plain', enabled: false }])
  })

  it('has a place without a size for a menu at a point', () => {
    expect(menuWish([], { x: 3, y: 4 }).anchor).toEqual({ x: 3, y: 4, width: 0, height: 0 })
  })

  it.each([
    ['a', 'A'],
    ['right', 'RIGHT'],
    ['gone', undefined],
  ])('finds %s', (id, label) => {
    expect(itemWith([item('a'), SPLIT], id)?.label).toBe(label)
  })
})
