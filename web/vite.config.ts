import { readdir, readFile, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { constants, gzipSync } from 'node:zlib'
import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { loadEnv, type Plugin } from 'vite'
import { defineConfig } from 'vitest/config'

// Writes a compressed copy next to each script and style sheet. The Go server
// sends it as it is, so it compresses nothing itself. Only gzip: browsers
// accept Brotli only over HTTPS, and this app uses HTTP.
function gzipAssets(): Plugin {
  return {
    name: 'gzip-assets',
    apply: 'build',
    async writeBundle({ dir }) {
      const assets = join(dir!, 'assets')
      const names = (await readdir(assets)).filter((name) => /\.(js|css|svg)$/.test(name))
      await Promise.all(
        names.map(async (name) => {
          const content = await readFile(join(assets, name))
          const packed = gzipSync(content, { level: constants.Z_BEST_COMPRESSION })
          if (packed.length < content.length) await writeFile(join(assets, `${name}.gz`), packed)
        }),
      )
    },
  }
}

// The port of the Go server: the port of ADDR, from the environment or from the
// .env file of the project, as the server reads it. Only this file uses it, so
// no setting reaches the built pages.
function serverPort(mode: string): string {
  const root = fileURLToPath(new URL('..', import.meta.url))
  const { ADDR } = loadEnv(mode, root, 'ADDR')
  return /:(\d+)$/.exec(ADDR ?? '')?.[1] ?? '8080'
}

// https://vite.dev/config/
export default defineConfig(({ mode }) => ({
  plugins: [react(), tailwindcss(), gzipAssets()],
  build: {
    // Vite minifies the scripts and styles, removes unused code, and puts a
    // hash of the content in each file name.
    rolldownOptions: {
      output: {
        codeSplitting: {
          // React changes rarely. In its own file, it stays in the browser's
          // cache when only the app changes.
          groups: [{ name: 'react', test: /node_modules[\\/](react|react-dom|scheduler)[\\/]/ }],
        },
      },
    },
  },
  server: {
    // In development the Go server answers the API calls.
    proxy: { '/api': `http://127.0.0.1:${serverPort(mode)}` },
  },
  test: {
    environment: 'jsdom',
  },
}))
