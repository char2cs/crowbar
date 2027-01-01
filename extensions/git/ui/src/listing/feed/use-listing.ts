import { useCallback, useEffect, useRef, useState } from 'react'
import { followComputer } from '@/frame/follow-computer'
import { followStatus } from '@/frame/follow-status'
import type { DiffScope } from '@/listing/diff-scope'
import type { FollowedListing } from './followed-listing'
import type { Listing } from './listing'
import { getFilePage } from '@/listing/listing-api'
import { ListingFeed, NO_LISTING } from './listing-feed'

interface Held {
  key: string
  listing: Listing
}

interface FollowedFeed {
  refresh(): void
  stop(): void
}

function followListing(scope: DiffScope, show: (listing: Listing) => void): FollowedFeed {
  const feed = new ListingFeed((from) => getFilePage(scope, from), show)
  const refresh = () => feed.refresh()
  refresh()
  const unfollow = scope.commit ? followComputer(refresh) : followStatus(scope.wsId, refresh)
  const stop = () => {
    feed.stop()
    unfollow()
  }
  return { refresh, stop }
}

export function useListing(scope: DiffScope | null): FollowedListing {
  const { wsId = '', commit, uncommitted } = scope ?? {}
  const key = `${wsId}\u0000${commit ?? ''}\u0000${uncommitted ?? false}`
  const [held, setHeld] = useState<Held>({ key, listing: NO_LISTING })
  const feed = useRef<FollowedFeed | null>(null)

  useEffect(() => {
    const show = (listing: Listing) => setHeld({ key, listing })
    feed.current = wsId === '' ? null : followListing({ wsId, commit, uncommitted }, show)
    return feed.current?.stop
  }, [key, wsId, commit, uncommitted])

  const refresh = useCallback(() => feed.current?.refresh(), [])
  const listing = held.key === key ? held.listing : NO_LISTING
  return { ...listing, refresh }
}
