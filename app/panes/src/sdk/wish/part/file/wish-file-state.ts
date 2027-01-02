export type WishFileState =
  | { kind: 'uploading'; percent: number }
  | { kind: 'waiting' }
  | { kind: 'done' }
  | { kind: 'failed'; retry: boolean }
