import type { IdentityDto } from '../types/identity-dto'

export class IdentityCache {
  private readonly known = new Map<string, IdentityDto>()
  private readonly pending = new Map<string, Promise<IdentityDto | null>>()

  constructor(private readonly read: (wsId: string) => Promise<IdentityDto>) {}

  cached(wsId: string): IdentityDto | null {
    return this.known.get(wsId) ?? null
  }

  resolve(wsId: string): Promise<IdentityDto | null> {
    const known = this.cached(wsId)
    if (known) return Promise.resolve(known)
    const pending = this.pending.get(wsId) ?? this.fetch(wsId)
    this.pending.set(wsId, pending)
    return pending
  }

  private fetch(wsId: string): Promise<IdentityDto | null> {
    return this.read(wsId)
      .then((identity) => this.remember(wsId, identity))
      .catch(() => null)
      .finally(() => this.pending.delete(wsId))
  }

  private remember(wsId: string, identity: IdentityDto): IdentityDto {
    this.known.set(wsId, identity)
    return identity
  }
}
