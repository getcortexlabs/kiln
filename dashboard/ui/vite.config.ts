import { mavisWeb } from '@getcortexlabs/mavis-web/vite'
import vue from '@vitejs/plugin-vue'
import { readFile } from 'node:fs/promises'
import { defineConfig, type Plugin } from 'vite'

const server = process.env.KILN_URL ?? 'http://localhost:8090/kiln'
const { origin, pathname: prefix } = new URL(server)

function shell(): Plugin {
  return {
    name: 'kiln-shell',
    apply: 'serve',
    configureServer(vite) {
      vite.middlewares.use(async (req, res, next) => {
        const path = req.url ?? ''
        if (req.method !== 'GET' || !path.startsWith(prefix + '/') ||
            (!req.headers.accept?.includes('text/html') && !path.startsWith(prefix + '/?lang='))) return next()
        try {
          const cookie = (req.headers.cookie ?? '').split('; ').filter(c => /^kiln_(lang|theme)=/.test(c)).join('; ')
          const page = await fetch(origin + path, {
            headers: { cookie, 'accept-language': req.headers['accept-language'] ?? '' },
            redirect: 'manual',
          })
          if (page.status === 303) {
            res.writeHead(303, { location: page.headers.get('location')!, 'set-cookie': page.headers.getSetCookie() })
            return res.end()
          }
          const body = await page.text()
          const boot = body.match(/<script type="application\/json" id="boot">.*?<\/script>/s)
          if (!boot) throw new Error(`no kiln dashboard at ${server}: go run ./dashboard/internal/demo`)
          const html = await vite.transformIndexHtml(path, await readFile('index.html', 'utf8'))
          res.setHeader('Content-Type', 'text/html; charset=utf-8')
          res.end(html.replace('<!--boot-->', () => boot[0]).replace('<html lang="en">', () => body.match(/<html [^>]*>/)![0]))
        } catch (err) {
          next(err)
        }
      })
    },
  }
}

export default defineConfig(({ command }) => ({
  base: command === 'serve' ? `${prefix}/` : './',
  plugins: [vue(), mavisWeb(), shell()],
  server: {
    port: 5180,
    proxy: {
      [`${prefix}/api`]: {
        target: origin,
        changeOrigin: true,
        configure(proxy) {
          proxy.on('proxyReq', (out, req) => {
            if (req.headers.origin === `http://${req.headers.host}`) out.setHeader('Origin', origin)
          })
        },
      },
    },
  },
  build: {
    outDir: '../dist',
    emptyOutDir: true,
    manifest: 'manifest.json',
    target: 'es2022',
    assetsInlineLimit: 0,
    modulePreload: { polyfill: false },
    rollupOptions: {
      input: 'src/main.ts',
      output: {
        manualChunks(id) {
          if (id.includes('/node_modules/@vue/') || id.includes('/node_modules/vue/')) return 'vue'
          if (id.includes('/node_modules/@rafaelaugusto/jolt/') && !id.includes('/web/vue')) return 'jolt'
        },
      },
    },
  },
}))
