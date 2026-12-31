export type WishFileState =
  { kind: 'uploading'; percent: number } | { kind: 'done' } | { kind: 'failed'; retry: boolean }
