#!/usr/bin/env node
/**
 * 图标系统一致性与防回归检查脚本：
 * 1. 校验 frontend/src/m3/icons.ts 与 admin/src/m3/icons.ts 完全一致。
 * 2. 校验前端与管理端无 material-symbols 字体或类名残留。
 * 3. 静态扫描所有字面量图标引用，确保均已在 ICONS 中注册。
 */
import { createHash } from 'node:crypto'
import { existsSync, readdirSync, readFileSync } from 'node:fs'
import { dirname, join, relative, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const feIconsPath = resolve(root, 'frontend/src/m3/icons.ts')
const adIconsPath = resolve(root, 'admin/src/m3/icons.ts')

const errors = []

function sha256(file) {
  return createHash('sha256').update(readFileSync(file)).digest('hex')
}

function walk(dir) {
  const out = []
  if (!existsSync(dir)) return out
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const full = join(dir, entry.name)
    if (entry.isDirectory()) out.push(...walk(full))
    else if (/\.(vue|ts|css|html)$/.test(entry.name)) out.push(full)
  }
  return out
}

// 1. 双端 icons.ts 一致性检查
if (!existsSync(feIconsPath) || !existsSync(adIconsPath)) {
  errors.push('缺少 frontend/src/m3/icons.ts 或 admin/src/m3/icons.ts')
} else if (sha256(feIconsPath) !== sha256(adIconsPath)) {
  errors.push('frontend/src/m3/icons.ts 与 admin/src/m3/icons.ts 不一致，请同步两端图标定义')
}

// 解析已注册图标名
const definedIcons = new Set()
if (existsSync(feIconsPath)) {
  const txt = readFileSync(feIconsPath, 'utf8')
  for (const m of txt.matchAll(/^  ([a-z0-9_]+):\s*\{/gm)) {
    definedIcons.add(m[1])
  }
}

// 2. 字体图标残留检查
for (const pkgFile of ['frontend/package.json', 'admin/package.json']) {
  const full = resolve(root, pkgFile)
  if (existsSync(full) && readFileSync(full, 'utf8').includes('"material-symbols"')) {
    errors.push(`${pkgFile} 仍残留 material-symbols 依赖`)
  }
}

const scanRoots = [
  resolve(root, 'frontend/src'),
  resolve(root, 'admin/src'),
  resolve(root, 'frontend/index.html'),
  resolve(root, 'admin/index.html'),
]

const filesToScan = scanRoots.flatMap((p) => (p.endsWith('.html') ? (existsSync(p) ? [p] : []) : walk(p)))

const staticPatterns = [
  /<MIcon\b[^>]*?(?<!:)\bname="([a-z0-9_]+)"/g,
  /<MIconButton\b[^>]*?(?<!:)\bicon="([a-z0-9_]+)"/g,
  /<(?:MButton|MChip|MFab|MBanner|MDialog|MEmptyState|MTag|MListItem|MMenuItem|MToggleButton|MAvatar|MStatusPill)\b[^>]*?(?<!:)\b(?:icon|leading-icon|trailing-icon)="([a-z0-9_]+)"/g,
  /\b(?:icon|leadingIcon|trailingIcon|activeIcon):\s*'([a-z0-9_]+)'/g,
]

for (const file of filesToScan) {
  const rel = relative(root, file).replace(/\\/g, '/')
  const content = readFileSync(file, 'utf8')

  if (rel !== 'frontend/src/data/legal.ts' && /material-symbols|material-icons/i.test(content)) {
    errors.push(`${rel} 存在 material-symbols/material-icons 残留引用`)
  }

  if (rel.endsWith('m3/icons.ts')) continue

  for (const re of staticPatterns) {
    for (const m of content.matchAll(re)) {
      const iconName = m[1]
      if (!definedIcons.has(iconName)) {
        errors.push(`${rel} 使用了未在 icons.ts 注册的图标 "${iconName}"`)
      }
    }
  }
}

if (errors.length > 0) {
  console.error('❌ 图标系统检查未通过：')
  for (const err of errors) console.error(`  - ${err}`)
  process.exit(1)
}

console.log(`✅ 图标系统检查通过（已注册 ${definedIcons.size} 个 SVG 图标，双端一致，无字体残留）`)
