interface StoredPath {
  path: string
  name: string
  size?: number
}

interface StoredBytes {
  bytes: ArrayBuffer
  name: string
  type: string
  lastModified: number
}

export type StoredDraftFile = StoredPath | StoredBytes
