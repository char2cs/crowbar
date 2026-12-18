import type { DropMode } from '../policy/drop-mode'
import type { RowRect } from './row-rect'

export interface RowHit<Row> {
  kind: 'row'
  row: Row & { mode: DropMode }
  rect: RowRect
  axis: 'x' | 'y'
}
