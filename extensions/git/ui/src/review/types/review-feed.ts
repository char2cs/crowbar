export interface ReviewFeed<T> {
  value: T
  loaded: boolean
  replace(next: T): void
}
