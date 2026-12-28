export interface FilePart {
  offset: number
  lines: number
  oldStart: number
  newStart: number
  context: number
  added: number
  removed: number
}
