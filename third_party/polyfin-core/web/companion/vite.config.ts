import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vite'

/**
 * The browser script: one classic script, as userscript managers run it, without framework,
 * remote code or eval, into dist/companion/ after the admin app's build. Polyfin embeds it with
 * the admin app, and serves it with its header at /companion/polyfin-companion.user.js. Not
 * minified, so that a manager's page shows it as written.
 */
export default defineConfig({
  publicDir: false,
  logLevel: 'warn',
  build: {
    outDir: fileURLToPath(new URL('../dist/companion', import.meta.url)),
    emptyOutDir: true,
    target: 'es2022',
    minify: false,
    lib: {
      entry: fileURLToPath(new URL('./src/main.ts', import.meta.url)),
      formats: ['iife'],
      name: 'polyfinCompanion',
      fileName: () => 'polyfin-companion.js',
    },
  },
})
