export class OwningChatNotRecordedError extends Error {
  constructor(readonly wsId: string) {
    super(`no owning chat recorded for workspace ${wsId}`)
    this.name = 'OwningChatNotRecordedError'
  }
}
