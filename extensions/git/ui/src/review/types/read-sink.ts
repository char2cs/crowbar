export interface ReadSink<T> {
  arrived(value: T): void
  failed(error: unknown): void
}
