export class KeyedFollower {
  private readonly held = new Map<string, () => void>()

  constructor(
    private readonly follow: (key: string) => () => void,
    private readonly forget: (key: string) => void = () => {},
  ) {}

  set(keys: readonly string[]): void {
    const wanted = new Set(keys)
    const gone = [...this.held].filter(([key]) => !wanted.has(key))
    gone.forEach(([key, release]) => this.drop(key, release))
    const added = keys.filter((key) => !this.held.has(key))
    added.forEach((key) => this.held.set(key, this.follow(key)))
  }

  stop(): void {
    this.held.forEach((release) => release())
    this.held.clear()
  }

  private drop(key: string, release: () => void): void {
    this.held.delete(key)
    release()
    this.forget(key)
  }
}
