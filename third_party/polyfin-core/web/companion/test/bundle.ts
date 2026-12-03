// The script as Polyfin serves it: the head internal/server/testdata/companion-head.user.js keeps
// (its metadata block and its values, as TestCompanionScriptHead checks the route writes them),
// then the script built from the sources, as web/companion/vite.config.ts builds it.

import { readFile } from 'node:fs/promises'
import { fileURLToPath } from 'node:url'
import { build } from 'vite'

/** The server's values in the kept head. */
export const servedServer = {
  address: 'http://192.168.1.10:8096',
  id: '0123456789abcdef0123456789abcdef',
}

interface Output {
  output: { type: string; code?: string }[]
}

export async function servedScript(): Promise<string> {
  const [head, built] = await Promise.all([
    readFile(
      new URL('../../../internal/server/testdata/companion-head.user.js', import.meta.url),
      'utf8',
    ),
    build({
      configFile: fileURLToPath(new URL('../vite.config.ts', import.meta.url)),
      logLevel: 'silent',
      build: { write: false, emptyOutDir: false },
    }),
  ])
  const outputs = (Array.isArray(built) ? built : [built]) as Output[]
  const code = outputs[0]?.output.find((file) => file.type === 'chunk')?.code
  if (!code) throw new Error('the build gave no script')
  return head + code
}
