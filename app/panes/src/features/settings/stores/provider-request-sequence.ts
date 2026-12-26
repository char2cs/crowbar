export class ProviderRequestSequence {
  private loads = 0
  private writes = 0

  beginLoad(): number {
    this.loads += 1
    return this.loads
  }

  isLatestLoad(seq: number): boolean {
    return seq === this.loads
  }

  currentWrite(): number {
    return this.writes
  }

  beginWrite(): number {
    this.writes += 1
    return this.writes
  }

  isLatestWrite(seq: number): boolean {
    return seq === this.writes
  }
}
