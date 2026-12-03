// The site adapters, and the one serving a host.

import { imdb } from './imdb.ts'
import { letterboxd } from './letterboxd.ts'
import { tmdb } from './tmdb.ts'
import { trakt } from './trakt.ts'
import { tvdb } from './tvdb.ts'
import type { SiteAdapter } from './types.ts'

export const adapters: readonly SiteAdapter[] = [imdb, tmdb, trakt, letterboxd, tvdb]

/** The adapter serving `hostname` (as `location.hostname` gives it), if any. */
export function adapterFor(hostname: string): SiteAdapter | undefined {
  return adapters.find((adapter) => adapter.hosts.includes(hostname))
}
