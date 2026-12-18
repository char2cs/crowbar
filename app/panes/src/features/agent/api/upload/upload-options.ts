export interface UploadOptions {
  onProgress?(loaded: number, total: number): void
  signal?: AbortSignal
}
