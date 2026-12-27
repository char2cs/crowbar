import type { Listing } from './listing'

export interface FollowedListing extends Listing {
  refresh(): void
}
