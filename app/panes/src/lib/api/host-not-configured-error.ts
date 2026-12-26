export class HostNotConfiguredError extends Error {
  constructor(readonly hostId: string) {
    super(`unknown host "${hostId}"`)
    this.name = 'HostNotConfiguredError'
  }
}
