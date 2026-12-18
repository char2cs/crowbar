import { anyModeAllowed, dropModeAt } from '../policy/drop-core'
import type { DropPolicy } from '../policy/drop-policy'
import type { DropTargetBase } from '../policy/drop-target-base'
import type { DragSubjectBase } from './drag-subject-base'
import type { DropRowSpec } from './drop-row-spec'
import type { RowHit } from './row-hit'
import type { DropRowDom } from './drop-row-dom'
import type { DropZone } from '../policy/drop-zone'

const GHOST_SELECTOR = '[data-drag-ghost]'

const X_AXIS_SELECTOR = '[data-drop-axis="x"]'

const AXIS = { x: 'x', y: 'y' } as const

type Fields = Record<string, unknown>

function rowProps(spec: DropRowSpec, row: DragSubjectBase): Record<string, string | undefined> {
  const fields = row as unknown as Fields
  const props: Record<string, string | undefined> = {
    [spec.kinds[row.kind]]: row.id,
    [spec.parentAttr]: row.parentId ?? '',
  }
  for (const [field, attr] of Object.entries(spec.strings ?? {})) {
    props[attr] = fields[field] as string | undefined
  }
  for (const [field, attr] of Object.entries(spec.flags ?? {})) {
    props[attr] = fields[field] ? '' : undefined
  }
  return props
}

function rowOfKind(spec: DropRowSpec, kind: string, el: Element, id: string): Fields {
  const row: Fields = { kind, id, parentId: el.getAttribute(spec.parentAttr) ?? '' }
  for (const [field, attr] of Object.entries(spec.strings ?? {})) {
    row[field] = el.getAttribute(attr) ?? undefined
  }
  for (const [field, attr] of Object.entries(spec.flags ?? {})) row[field] = el.hasAttribute(attr)
  return row
}

function readRow<Row>(spec: DropRowSpec, el: Element): Row | null {
  const kind = Object.keys(spec.kinds).find((k) => el.hasAttribute(spec.kinds[k]))
  if (kind === undefined) return null
  const id = el.getAttribute(spec.kinds[kind]) as string
  return rowOfKind(spec, kind, el, id) as Row
}

function elementOf(
  spec: DropRowSpec,
  subject: { kind: string; id: string },
  root: ParentNode,
): HTMLElement | null {
  const attr = spec.kinds[subject.kind]
  if (!attr) return null
  return root.querySelector<HTMLElement>(`[${attr}="${subject.id}"]`)
}

export function createDropRowDom<Row extends DragSubjectBase>(spec: DropRowSpec): DropRowDom<Row> {
  const read = (el: Element) => readRow<Row>(spec, el)
  return {
    props: (row) => rowProps(spec, row),
    read,
    readAll: (selector, root: ParentNode = document) =>
      Array.from(root.querySelectorAll(selector), read).filter((row): row is Row => row !== null),
    elementFor: (subject, root: ParentNode = document) => elementOf(spec, subject, root),
  }
}

interface Point {
  x: number
  y: number
}

interface RowProbe<S extends DragSubjectBase, Row extends DropTargetBase> {
  point: Point
  subjects: readonly S[]
  policy: DropPolicy<S, Row>
}

function resolveRow<S extends DragSubjectBase, Row extends DropTargetBase>(
  row: Row,
  el: Element,
  probe: RowProbe<S, Row>,
): RowHit<Row> | null {
  const { point, subjects, policy } = probe
  const allowed = policy.allowedModes(subjects, row)
  if (!anyModeAllowed(allowed)) return null
  const rect = el.getBoundingClientRect()
  if (rect.height <= 0 || rect.width <= 0) return null
  const axis = el.closest(X_AXIS_SELECTOR) ? AXIS.x : AXIS.y
  const ratio =
    axis === AXIS.x ? (point.x - rect.left) / rect.width : (point.y - rect.top) / rect.height
  const mode = dropModeAt(ratio, allowed, policy.edgeBandFor(row.kind))
  return mode === null ? null : { kind: 'row', row: { ...row, mode }, rect, axis }
}

function hitAt<S extends DragSubjectBase, Row extends DropTargetBase, Hit>(
  el: Element,
  zones: ReadonlyArray<DropZone<S, Hit>>,
  dom: DropRowDom<Row>,
  probe: RowProbe<S, Row>,
): { hit: RowHit<Row> | Hit | null } | null {
  const matched = zones.find((z) => el.hasAttribute(z.attr))
  if (matched) return { hit: matched.hit(probe.subjects, el, probe.point) }
  const row = dom.read(el)
  return row ? { hit: resolveRow(row, el, probe) } : null
}

function firstHit<S extends DragSubjectBase, Row extends DropTargetBase, Hit>(
  candidates: Element[],
  zones: ReadonlyArray<DropZone<S, Hit>>,
  dom: DropRowDom<Row>,
  probe: RowProbe<S, Row>,
): RowHit<Row> | Hit | null {
  for (const el of candidates) {
    const found = hitAt(el, zones, dom, probe)
    if (found) return found.hit
  }
  return null
}

export function createDropHitTest<
  S extends DragSubjectBase,
  Row extends DropTargetBase,
  Hit = never,
>(
  dom: DropRowDom<Row>,
  policy: DropPolicy<S, Row>,
  zone?: DropZone<S, Hit> | ReadonlyArray<DropZone<S, Hit>>,
): (x: number, y: number, subjects: readonly S[]) => RowHit<Row> | Hit | null {
  const zones: ReadonlyArray<DropZone<S, Hit>> =
    zone === undefined ? [] : Array.isArray(zone) ? zone : [zone]
  return (x, y, subjects) => {
    const probe = { point: { x, y }, subjects, policy }
    const candidates = document.elementsFromPoint(x, y).filter((el) => !el.closest(GHOST_SELECTOR))
    return firstHit(candidates, zones, dom, probe)
  }
}
