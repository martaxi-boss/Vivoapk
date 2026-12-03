import assert from 'node:assert/strict'
import { test } from 'node:test'
import type { ItemDto, SessionDto } from '../src/api.ts'
import { devices, foundItem, isOnWatchlist, pickItem } from '../src/convert.ts'
import { format, languageOf, translator } from '../src/i18n/index.ts'
import en from '../src/i18n/en.ts'
import fr from '../src/i18n/fr.ts'

const movie = (id: string, ids: Record<string, string>): ItemDto => ({
  Id: id,
  Name: id,
  Type: 'Movie',
  ProviderIds: ids,
})

test('pickItem prefers the item whose own ids match, in the values order', () => {
  const items = [movie('a', { Tmdb: '1' }), movie('b', { Imdb: 'tt0007101', Tmdb: '9101' })]
  assert.equal(pickItem(items, ['imdb.tt0007101'])?.Id, 'b')
  assert.equal(pickItem(items, ['tmdb.1', 'imdb.tt0007101'])?.Id, 'a')
  assert.equal(pickItem(items, ['trakt.slug'])?.Id, 'a')
  assert.equal(pickItem([], ['imdb.tt0007101']), undefined)
})

test('watchlist: a movie by itself, a series by its episodes', () => {
  const list = { Items: [{ Id: 'm1' }, { Id: 'e1', SeriesId: 's1' }, { Id: 's2' }] }
  assert.equal(isOnWatchlist(movie('m1', {}), list), true)
  assert.equal(isOnWatchlist(movie('m2', {}), list), false)
  assert.equal(isOnWatchlist({ Id: 's1', Name: 's', Type: 'Series' }, list), true)
  assert.equal(isOnWatchlist({ Id: 's2', Name: 's', Type: 'Series' }, list), true)
  assert.equal(isOnWatchlist({ Id: 's3', Name: 's', Type: 'Series' }, list), false)
})

test('a found episode keeps its series, numbers and resume point', () => {
  const item = foundItem(
    {
      Id: 'e1',
      Name: 'Example Episode',
      Type: 'Episode',
      SeriesName: 'Example Series',
      ParentIndexNumber: 1,
      IndexNumber: 1,
      UserData: { IsFavorite: true, PlaybackPositionTicks: 42 },
    },
    true,
  )
  assert.deepEqual(item, {
    id: 'e1',
    type: 'Episode',
    name: 'Example Episode',
    year: undefined,
    seriesName: 'Example Series',
    season: 1,
    episode: 1,
    isFavorite: true,
    onWatchlist: true,
    resumeTicks: 42,
  })
  assert.equal(foundItem({ Id: 'x', Name: 'x', Type: 'BoxSet' }, false).type, 'Movie')
})

test('devices leave out the script itself and apps that take no commands', () => {
  const session = (id: string, device: string, control = true): SessionDto => ({
    Id: id,
    DeviceId: device,
    DeviceName: `${device} name`,
    Client: 'App',
    SupportsMediaControl: control,
  })
  const list = devices(
    [session('a', 'tv'), session('b', 'script'), session('c', 'phone', false)],
    'script',
  )
  assert.deepEqual(list, [{ sessionId: 'a', name: 'tv name' }])
})

test('languages: French browsers get French, the others English', () => {
  assert.equal(languageOf(['fr-CA', 'en']), 'fr')
  assert.equal(languageOf(['de-DE', 'fr']), 'en')
  assert.equal(languageOf([]), 'en')
  assert.equal(format('Added to {name}', { name: 'Weekend' }), 'Added to Weekend')
  assert.equal(format('{missing} stays'), '{missing} stays')
  assert.equal(translator('fr')('donePlaylist', { name: 'Weekend' }), 'Ajouté à Weekend')
})

test('every English text has its French, with the same placeholders', () => {
  const placeholders = (text: string) => [...text.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort()
  for (const [key, text] of Object.entries(en)) {
    const french = fr[key as keyof typeof en]
    assert.equal(typeof french, 'string', key)
    assert.deepEqual(placeholders(french), placeholders(text), key)
  }
})
