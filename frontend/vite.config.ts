import { cpSync, existsSync, readFileSync, statSync } from 'node:fs'
import { extname, resolve, sep } from 'node:path'
import { fileURLToPath } from 'node:url'
import { defineConfig, type Connect, type Plugin } from 'vite'
import vue from '@vitejs/plugin-vue'
import tailwindcss from '@tailwindcss/vite'

const PDFJS_ASSET_DIRS = ['cmaps', 'standard_fonts', 'wasm', 'iccs'] as const

const MIME_TYPES: Record<string, string> = {
  '.bcmap': 'application/octet-stream',
  '.wasm': 'application/wasm',
  '.mjs': 'application/javascript; charset=utf-8',
  '.js': 'application/javascript; charset=utf-8',
  '.json': 'application/json; charset=utf-8',
  '.icc': 'application/vnd.iccprofile',
  '.pfb': 'application/octet-stream',
  '.ttf': 'font/ttf',
  '.otf': 'font/otf',
  '.txt': 'text/plain; charset=utf-8',
}

/**
 * 暴露 pdfjs-dist 运行期必需的静态资源（CJK CMap、标准字体、WASM 解码器与 ICC 色彩配置），
 * 避免向仓库提交大量二进制文件并保证版本号与依赖严格同步。
 */
function pdfjsAssetsPlugin(): Plugin {
  const frontendDir = fileURLToPath(new URL('.', import.meta.url))
  const pdfjsRoot = resolve(frontendDir, 'node_modules/pdfjs-dist')
  let normalizedBase = '/'
  let outDir = resolve(frontendDir, 'dist')

  function registerMiddleware(middlewares: Connect.Server) {
    const prefix = `${normalizedBase}pdfjs/`
    middlewares.use((req, res, next) => {
      const rawUrl = req.url?.split('?')[0] ?? ''
      if (!rawUrl.startsWith(prefix)) {
        next()
        return
      }
      const rel = rawUrl.slice(prefix.length)
      const [topDir] = rel.split('/')
      if (!topDir || !PDFJS_ASSET_DIRS.includes(topDir as (typeof PDFJS_ASSET_DIRS)[number])) {
        next()
        return
      }
      try {
        const targetPath = resolve(pdfjsRoot, decodeURIComponent(rel))
        if (!targetPath.startsWith(pdfjsRoot + sep) || !existsSync(targetPath)) {
          next()
          return
        }
        if (!statSync(targetPath).isFile()) {
          next()
          return
        }
        const mime = MIME_TYPES[extname(targetPath).toLowerCase()] ?? 'application/octet-stream'
        res.setHeader('Content-Type', mime)
        res.setHeader('Cache-Control', 'public, max-age=86400')
        res.end(readFileSync(targetPath))
      } catch {
        next()
      }
    })
  }

  return {
    name: 'nekohub-pdfjs-assets',
    configResolved(config) {
      const rawBase = config.base || '/'
      normalizedBase = rawBase.startsWith('./')
        ? '/'
        : rawBase.endsWith('/')
          ? rawBase
          : `${rawBase}/`
      outDir = resolve(config.root, config.build.outDir)
    },
    configureServer(server) {
      registerMiddleware(server.middlewares)
    },
    configurePreviewServer(server) {
      registerMiddleware(server.middlewares)
    },
    writeBundle(outputOptions) {
      const targetRoot = resolve(outputOptions.dir ?? outDir, 'pdfjs')
      for (const dir of PDFJS_ASSET_DIRS) {
        const src = resolve(pdfjsRoot, dir)
        if (!existsSync(src)) continue
        cpSync(src, resolve(targetRoot, dir), { recursive: true })
      }
    },
  }
}

export default defineConfig({
  plugins: [vue(), tailwindcss(), pdfjsAssetsPlugin()],
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://localhost:18086',
        changeOrigin: true,
      },
    },
  },
})
