/** System › Statistics, and each user's own under My account. */
const statistics = {
  statistics: {
    title: 'Statistics',
    description:
      'How the server is used: hours watched, the titles, apps and devices, and how videos reach the apps. Songs and audiobooks are not counted.',
    period: 'Period',
    periods: { '7d': '7 days', '30d': '30 days', year: 'Year', all: 'All' },
    user: 'User',
    allUsers: 'All users',
    exportCsv: 'Export CSV',
    historyOff: {
      server: 'The playback history is off: new playbacks are not counted.',
      own: 'The playback history is off on this server: new playbacks are not counted.',
    },
    openSettings: 'Open Settings › Playback',
    empty: 'No playback in this period',
    emptyHint: 'Videos played for at least 10 seconds in a Jellyfin app show here once they stop.',
    figures: {
      played: 'Hours watched',
      plays: 'Playbacks',
      users: 'Users',
      sent: 'Data sent',
      received: 'Data received',
    },
    receivedHelp:
      'Data received is what the whole server read from its sources over the days of the period. Reads the source cache answered are not counted.',
    perDay: 'Hours watched per day',
    perMonth: 'Hours watched per month',
    perUser: 'Hours watched per user',
    movies: 'Most played movies',
    series: 'Most played series',
    channels: 'Most played channels',
    apps: 'Apps',
    devices: 'Devices',
    methods: 'How videos play',
    methodNames: {
      direct_play: 'Direct play',
      direct_stream: 'Remux',
      conversion: 'Conversion',
      video_conversion: 'Video conversion',
      audio_conversion: 'Audio conversion',
      '': 'Not known',
    },
    hours: 'Busiest hours',
    hoursHelp: 'Hours watched at each hour of the week, in your time zone.',
    hoursCell: (day: string, hour: string, time: string) => `${day} ${hour}: ${time}`,
    plays: (count: number) => (count === 1 ? '1 playback' : `${count} playbacks`),
    users: (count: number) => (count === 1 ? '1 user' : `${count} users`),
    share: (percent: string) => `${percent} of playbacks`,
    none: 'None in this period.',
    unknownApp: 'Unknown app',
    unknownDevice: 'Unknown device',
    bar: (label: string, time: string) => `${label}: ${time}`,
    history: 'Recent playbacks',
    historyEmpty: 'No playback in this period.',
    columns: {
      played: 'Played',
      sent: 'Data sent',
    },
    appOn: (app: string, device: string) => (app && device ? `${app} on ${device}` : app || device),
    /** A playback a guest started through a share link. */
    shared: 'Shared',
    sharedHelp: 'Played by a guest through a share link',
    sharedLink: 'Shared link',
    /** The device of a guest's playback through a share link. */
    webBrowser: 'Web browser',
    showMore: 'Show more',
    loadingMore: 'Loading…',
  },
}

export default statistics
