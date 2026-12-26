export class FrameError extends Error {
  constructor(
    message: string,
    readonly scope?: string,
  ) {
    super(message)
    this.name = 'FrameError'
  }
}
