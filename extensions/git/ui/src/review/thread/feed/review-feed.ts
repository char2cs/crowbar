export interface ReviewFeed<T> {
  value: T
  loaded: boolean
  failed: boolean
  replace(next: T): void
}
