#!/usr/bin/env node
/**
 * 把 frontend/src/m3 同步到 admin/src/m3。
 *
 * 两端各自持有一份拷贝（不引入 workspace），这个脚本按内容哈希只覆盖有差异的文件，
 * 并删除 m3 源里已不存在的文件，避免两端手工漂移。
 *
 * 用法：node scripts/sync-m3.mjs            （在任意目录执行）
 *      或 npm run sync:m3                  （frontend / admin 均可）
 */
import { createHash } from 'node:crypto'
import { existsSync, mkdirSync, readdirSync, readFileSync, rmSync, statSync, writeFileSync } from 'node:fs'
import { dirname, join, relative, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const source = resolve(root, 'frontend/src/m3')
const target = resolve(root, 'admin/src/m3')

if (!existsSync(source)) {
  console.error(`✗ 源目录不存在：${source}`)
  process.exit(1)
}

function walk(dir, base = dir) {
  const files = []
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const full = join(dir, entry.name)
    if (entry.isDirectory()) files.push(...walk(full, base))
    else files.push(relative(base, full).replace(/\\/g, '/'))
  }
  return files
}

function hash(file) {
  return createHash('sha256').update(readFileSync(file)).digest('hex')
}

const sourceFiles = walk(source).sort()
const targetFiles = existsSync(target) ? walk(target).sort() : []

const copied = []
const unchanged = []

for (const rel of sourceFiles) {
  const from = join(source, rel)
  const to = join(target, rel)
  if (existsSync(to) && hash(from) === hash(to)) {
    unchanged.push(rel)
    continue
  }
  mkdirSync(dirname(to), { recursive: true })
  writeFileSync(to, readFileSync(from))
  copied.push(rel)
}

const removed = []
for (const rel of targetFiles) {
  if (sourceFiles.includes(rel)) continue
  rmSync(join(target, rel))
  removed.push(rel)
}

// 清理已被删空的目录
function pruneEmptyDirs(dir) {
  if (!existsSync(dir)) return
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    if (entry.isDirectory()) pruneEmptyDirs(join(dir, entry.name))
  }
  if (readdirSync(dir).length === 0 && dir !== target) rmSync(dir, { recursive: true })
}
pruneEmptyDirs(target)

console.log(`m3 同步完成：${sourceFiles.length} 个文件`)
console.log(`  已更新 ${copied.length} 个`)
for (const rel of copied) console.log(`    ~ ${rel}`)
console.log(`  未变化 ${unchanged.length} 个`)
if (removed.length > 0) {
  console.log(`  已删除 ${removed.length} 个`)
  for (const rel of removed) console.log(`    - ${rel}`)
}
