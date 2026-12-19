export interface ReaderIntent {
  onWheel(event: React.WheelEvent): void
  onKeyDown(event: React.KeyboardEvent): void
  onTouchStart(event: React.TouchEvent): void
  onTouchMove(event: React.TouchEvent): void
}
