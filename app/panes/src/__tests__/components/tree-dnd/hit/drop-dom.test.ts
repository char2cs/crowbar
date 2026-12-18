import { afterEach, describe, expect, it, vi } from 'vitest'
import { ALL_MODES, EDGE_BAND_HEAVY, NO_MODES } from '@/components/tree-dnd/policy/drop-core'
import type { DropPolicy } from '@/components/tree-dnd/policy/drop-policy'
import type { DropTargetBase } from '@/components/tree-dnd/policy/drop-target-base'
import type { DragSubjectBase } from '@/components/tree-dnd/hit/drag-subject-base'
import type { AllowedModes } from '@/components/tree-dnd/policy/allowed-modes'
import { createDropHitTest, createDropRowDom } from '@/components/tree-dnd/hit/drop-dom'
import type { DropZone } from '@/components/tree-dnd/policy/drop-zone'
import type { DropRowSpec } from '@/components/tree-dnd/hit/drop-row-spec'

const REORDER_MODES: AllowedModes = { before: true, after: true, into: false }
const EDGE_BAND_CONTAINER = 0.2

interface NoteRow extends DropTargetBase {
  kind: 'note' | 'group'
  boardId?: string
  label?: string
}

const NOTE_SPEC: DropRowSpec = {
  kinds: { note: 'data-note-drop', group: 'data-note-group-drop' },
  parentAttr: 'data-note-parent',
  strings: { boardId: 'data-note-board', label: 'data-note-label' },
  flags: { expanded: 'data-note-expanded', hasChildren: 'data-note-children' },
}

const CARD_SPEC: DropRowSpec = { kinds: { card: 'data-card-drop' }, parentAttr: 'data-card-parent' }

const notes = createDropRowDom<NoteRow>(NOTE_SPEC)
const cards = createDropRowDom<DropTargetBase>(CARD_SPEC)

const notePolicy: DropPolicy<DragSubjectBase, NoteRow> = {
  allowedModes: (subjects, target): AllowedModes =>
    subjects.length > 0 && !subjects.some((s) => s.id === target.id) ? ALL_MODES : NO_MODES,
  edgeBandFor: (kind) => (kind === 'group' ? EDGE_BAND_CONTAINER : EDGE_BAND_HEAVY),
}

const ROW_TOP = 100
const ROW_HEIGHT = 40

function mount(props: Record<string, string | undefined>, top = ROW_TOP): HTMLElement {
  const el = document.createElement('div')
  for (const [key, value] of Object.entries(props)) {
    if (value !== undefined) el.setAttribute(key, value)
  }
  el.getBoundingClientRect = () =>
    ({ top, bottom: top + ROW_HEIGHT, height: ROW_HEIGHT, left: 0, width: 200 }) as DOMRect
  document.body.appendChild(el)
  return el
}

function stackAt(...els: Element[]): void {
  document.elementsFromPoint = vi.fn(() => els) as typeof document.elementsFromPoint
}

const at = (ratio: number) => ROW_TOP + ROW_HEIGHT * ratio

afterEach(() => {
  document.body.innerHTML = ''
  vi.restoreAllMocks()
})

describe('what a tree publishes about its rows', () => {
  it('round-trips every field the table names', () => {
    const row: NoteRow = {
      kind: 'note',
      id: 'n1',
      parentId: 'g1',
      boardId: 'b1',
      label: 'Shopping',
      expanded: true,
      hasChildren: true,
    }

    expect(notes.read(mount(notes.props(row)))).toEqual(row)
  })

  it('publishes flags by presence, so an ordinary row carries none of them', () => {
    const props = notes.props({ kind: 'group', id: 'g1', boardId: 'b1' })

    expect(props['data-note-group-drop']).toBe('g1')
    expect(props['data-note-expanded']).toBeUndefined()
    expect(props['data-note-children']).toBeUndefined()
    expect(props['data-note-label']).toBeUndefined()
  })

  it('always publishes a container, because a row with none is at the root', () => {
    expect(notes.props({ kind: 'note', id: 'n1' })['data-note-parent']).toBe('')
    expect(notes.read(mount(notes.props({ kind: 'note', id: 'n1' })))).toMatchObject({
      parentId: '',
      expanded: false,
      hasChildren: false,
    })
  })

  it('needs neither strings nor flags — a table may be kinds and a parent alone', () => {
    const el = mount(cards.props({ kind: 'card', id: 'c1', parentId: 'c0' }))

    expect(cards.read(el)).toEqual({ kind: 'card', id: 'c1', parentId: 'c0' })
  })

  it('grounds a row that carries an id but no container', () => {
    const el = document.createElement('div')
    el.setAttribute('data-note-drop', 'n1')

    expect(notes.read(el)).toMatchObject({ id: 'n1', parentId: '' })
  })

  it('reads the right kind when a table names several', () => {
    expect(notes.read(mount(notes.props({ kind: 'group', id: 'g1' })))).toMatchObject({
      kind: 'group',
      id: 'g1',
    })
  })

  it('is not a row when it carries none of this tree’s attributes', () => {
    expect(notes.read(document.createElement('div'))).toBeNull()
  })

  it('is invisible to the other tree, in both directions', () => {
    const note = mount(notes.props({ kind: 'note', id: 'n1' }))
    const card = mount(cards.props({ kind: 'card', id: 'c1' }))

    expect(cards.read(note)).toBeNull()
    expect(notes.read(card)).toBeNull()
  })
})

describe('finding rows in the document', () => {
  it('reads every row matching a selector, in document order', () => {
    for (const id of ['n1', 'n2']) {
      mount(notes.props({ kind: 'note', id })).setAttribute('role', 'treeitem')
    }

    expect(notes.readAll('[role="treeitem"]').map((r) => r.id)).toEqual(['n1', 'n2'])
  })

  it('skips matches that are not rows of this tree', () => {
    const stray = document.createElement('div')
    stray.setAttribute('role', 'treeitem')
    document.body.appendChild(stray)
    mount(notes.props({ kind: 'note', id: 'n1' })).setAttribute('role', 'treeitem')

    expect(notes.readAll('[role="treeitem"]').map((r) => r.id)).toEqual(['n1'])
  })

  it('scopes to a root when given one', () => {
    const scope = document.createElement('div')
    document.body.appendChild(scope)
    scope.appendChild(mount(notes.props({ kind: 'note', id: 'inside' })))
    mount(notes.props({ kind: 'note', id: 'outside' }))

    expect(notes.readAll('[data-note-drop]', scope).map((r) => r.id)).toEqual(['inside'])
    expect(notes.readAll('[data-note-drop]').map((r) => r.id)).toEqual(['inside', 'outside'])
  })

  it('finds the live element behind a subject', () => {
    const el = mount(notes.props({ kind: 'group', id: 'g1' }))

    expect(notes.elementFor({ kind: 'group', id: 'g1' })).toBe(el)
    expect(notes.elementFor({ kind: 'group', id: 'nope' })).toBeNull()
  })

  it('scopes elementFor to a root when given one', () => {
    const scope = document.createElement('div')
    document.body.appendChild(scope)
    const inside = mount(notes.props({ kind: 'note', id: 'n1' }))
    scope.appendChild(inside)

    expect(notes.elementFor({ kind: 'note', id: 'n1' }, scope)).toBe(inside)
    expect(notes.elementFor({ kind: 'note', id: 'n1' }, document.createElement('div'))).toBeNull()
  })

  it('finds nothing for a kind this tree does not publish', () => {
    mount(notes.props({ kind: 'note', id: 'n1' }))

    expect(cards.elementFor({ kind: 'note', id: 'n1' })).toBeNull()
  })
})

describe('the hit test, bound to a table and a policy', () => {
  const findNote = createDropHitTest(notes, notePolicy)
  const dragged: DragSubjectBase = { kind: 'note', id: 'dragged' }

  it.each([
    [0.1, 'before'],
    [0.5, 'into'],
    [0.9, 'after'],
  ])('resolves the pointer at %f of the row to %s', (ratio, mode) => {
    stackAt(mount(notes.props({ kind: 'note', id: 'n1' })))

    expect(findNote(0, at(ratio), [dragged])).toMatchObject({ row: { id: 'n1', mode } })
  })

  it.each([
    [20, 'before'],
    [100, 'into'],
    [180, 'after'],
  ])('reads the pointer at x=%i across a side-by-side strip as %s', (x, mode) => {
    const strip = document.createElement('div')
    strip.setAttribute('data-drop-axis', 'x')
    const row = mount(notes.props({ kind: 'note', id: 'n1' }))
    strip.appendChild(row)
    document.body.appendChild(strip)
    stackAt(row)

    expect(findNote(x, at(0.5), [dragged])).toMatchObject({ axis: 'x', row: { mode } })
  })

  it('uses the narrower band on the kind the policy calls a container', () => {
    stackAt(mount(notes.props({ kind: 'group', id: 'g1' })))

    expect(findNote(0, at(0.25), [dragged])).toMatchObject({ row: { mode: 'into' } })
  })

  it('hands back the rect it measured, so nothing measures the row twice', () => {
    stackAt(mount(notes.props({ kind: 'note', id: 'n1' })))

    expect(findNote(0, at(0.5), [dragged])).toMatchObject({
      kind: 'row',
      rect: { top: ROW_TOP, bottom: ROW_TOP + ROW_HEIGHT, left: 0, width: 200 },
    })
  })

  it("reads through a row's inner elements to the row itself", () => {
    const row = mount(notes.props({ kind: 'note', id: 'n1' }))
    const label = document.createElement('span')
    row.appendChild(label)
    stackAt(label, row)

    expect(findNote(0, at(0.5), [dragged])).toMatchObject({ row: { id: 'n1' } })
  })

  it('resolves nothing when the pointer is over no row at all', () => {
    stackAt(document.createElement('div'))

    expect(findNote(0, at(0.5), [dragged])).toBeNull()
  })

  it('stops at a refusing row rather than falling through to the one behind', () => {
    const refusing = mount(notes.props({ kind: 'note', id: 'dragged' }))
    const behind = mount(notes.props({ kind: 'note', id: 'n2' }))
    stackAt(refusing, behind)

    expect(findNote(0, at(0.5), [dragged])).toBeNull()
  })

  it('refuses a zero-height row rather than dividing by it', () => {
    const row = mount(notes.props({ kind: 'note', id: 'n1' }))
    row.getBoundingClientRect = () => ({ top: 0, bottom: 0, height: 0 }) as DOMRect
    stackAt(row)

    expect(findNote(0, 0, [dragged])).toBeNull()
  })

  it('never resolves to the drag ghost, and falls through to the real row underneath it', () => {
    const ghostWrap = document.createElement('div')
    ghostWrap.setAttribute('data-drag-ghost', '')
    const ghostClone = mount(notes.props({ kind: 'note', id: 'dragged' }))
    ghostWrap.appendChild(ghostClone)
    document.body.appendChild(ghostWrap)
    const real = mount(notes.props({ kind: 'group', id: 'g1' }))
    stackAt(ghostClone, real)

    expect(findNote(0, at(0.5), [dragged])).toMatchObject({ row: { id: 'g1', mode: 'into' } })
  })

  it('draws nothing when the position lands on a mode the matrix refused', () => {
    const beforeOnly = createDropHitTest(notes, {
      allowedModes: () => REORDER_MODES,
      edgeBandFor: () => EDGE_BAND_HEAVY,
    })
    const noAfter = createDropHitTest(notes, {
      allowedModes: (): AllowedModes => ({ before: true, after: false, into: false }),
      edgeBandFor: () => EDGE_BAND_HEAVY,
    })
    stackAt(mount(notes.props({ kind: 'note', id: 'n1' })))

    expect(beforeOnly(0, at(0.9), [dragged])).toMatchObject({ row: { mode: 'after' } })
    expect(noAfter(0, at(0.9), [dragged])).toBeNull()
  })
})

describe('a whole-region drop zone', () => {
  const TRASH_ATTR = 'data-note-trash'
  const findWithTrash = createDropHitTest(notes, notePolicy, {
    attr: TRASH_ATTR,
    hit: (subjects) =>
      subjects.every((s) => s.kind === 'note') ? ({ kind: 'trash' } as const) : null,
  })
  const dragged: DragSubjectBase = { kind: 'note', id: 'dragged' }

  const trash = () => {
    const el = document.createElement('div')
    el.setAttribute(TRASH_ATTR, '')
    return el
  }

  it('is hit before any row under it', () => {
    stackAt(trash(), mount(notes.props({ kind: 'note', id: 'n1' })))

    expect(findWithTrash(0, at(0.5), [dragged])).toEqual({ kind: 'trash' })
  })

  it('refusing the zone ends the hit test — it does not fall through to the rows', () => {
    stackAt(trash(), mount(notes.props({ kind: 'note', id: 'n1' })))

    expect(findWithTrash(0, at(0.5), [{ kind: 'group', id: 'g9' }])).toBeNull()
  })

  it('leaves rows alone when the pointer is nowhere near the zone', () => {
    stackAt(mount(notes.props({ kind: 'note', id: 'n1' })))

    expect(findWithTrash(0, at(0.5), [dragged])).toMatchObject({ kind: 'row' })
  })
})

describe('several whole-region drop zones at once', () => {
  const dragged: DragSubjectBase = { kind: 'note', id: 'dragged' }
  const ZONE_A_ATTR = 'data-zone-a'
  const ZONE_B_ATTR = 'data-zone-b'
  type EitherZoneHit = { kind: 'a' } | { kind: 'b' }
  const zoneA: DropZone<DragSubjectBase, EitherZoneHit> = {
    attr: ZONE_A_ATTR,
    hit: () => ({ kind: 'a' }),
  }
  const zoneB: DropZone<DragSubjectBase, EitherZoneHit> = {
    attr: ZONE_B_ATTR,
    hit: () => ({ kind: 'b' }),
  }
  const findEither = createDropHitTest(notes, notePolicy, [zoneA, zoneB])

  const makeZone = (attr: string) => {
    const el = document.createElement('div')
    el.setAttribute(attr, '')
    return el
  }

  it('checked in the order given — the first zone in the array wins when both are present', () => {
    stackAt(makeZone(ZONE_A_ATTR), makeZone(ZONE_B_ATTR))

    expect(findEither(0, at(0.5), [dragged])).toEqual({ kind: 'a' })
  })

  it('a later zone in the array still resolves when the earlier one is not the topmost element', () => {
    stackAt(makeZone(ZONE_B_ATTR))

    expect(findEither(0, at(0.5), [dragged])).toEqual({ kind: 'b' })
  })

  it('per-element compositing order still governs — a row painted above both zones wins', () => {
    stackAt(mount(notes.props({ kind: 'note', id: 'n1' })), makeZone(ZONE_A_ATTR))

    expect(findEither(0, at(0.5), [dragged])).toMatchObject({ kind: 'row' })
  })

  it('a bare single zone (not an array) keeps working exactly as before — every existing caller', () => {
    const findSingle = createDropHitTest(notes, notePolicy, zoneA)
    stackAt(makeZone(ZONE_A_ATTR))

    expect(findSingle(0, at(0.5), [dragged])).toEqual({ kind: 'a' })
  })

  it('no zone at all is still a plain row-only hit test', () => {
    const findNone = createDropHitTest(notes, notePolicy)
    stackAt(mount(notes.props({ kind: 'note', id: 'n1' })))

    expect(findNone(0, at(0.5), [dragged])).toMatchObject({ kind: 'row' })
  })
})
