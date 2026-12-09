export interface ReadSink<T> {
  arrived(value: T): void
}
