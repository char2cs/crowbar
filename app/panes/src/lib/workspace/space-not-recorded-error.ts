export class SpaceNotRecordedError extends Error {
  constructor(readonly key: string) {
    super(`no space known for ${key}`)
    this.name = 'SpaceNotRecordedError'
  }
}
