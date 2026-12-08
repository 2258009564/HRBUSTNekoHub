/**
 * 生成 M3E 固定色板与弹簧动效 token。
 *
 * 用法（仅在需要重新生成时手动执行，产物已入库）：
 *   node scripts/gen-palette.mjs
 *
 * 产物：
 *   src/m3/tokens/color.css   色调色板 + light/dark 角色色
 *   src/m3/tokens/motion.css  弹簧 linear() 曲线 + 经典缓动 + 时长
 *
 * 配色来源（唯一真源）：
 *   D:\.Resource\Project\BetterHRBUST\desktop\internal\theme\theme.go
 *   LightColorScheme() / DarkColorScheme()（与 BetterHRBUST Android 端 Color.kt 1:1 对齐）
 * 这里逐条照抄，不再从种子色推导，保证与桌面端「一模一样」。
 * 仅 4 个 M3 2025 新增的 dim 角色（Color.kt 未定义）由对应色调色板派生，并在注释中标明。
 *
 * 运行时不需要任何色彩计算库，本脚本依赖的 @material/material-color-utilities 仅为 devDependency。
 */
import { mkdirSync, writeFileSync } from 'node:fs'
import { register } from 'node:module'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

// @material/material-color-utilities@0.4.0 的 ESM 产物存在缺失扩展名的内部 import，
// 先注册解析钩子再动态导入，否则 Node 会直接抛 ERR_MODULE_NOT_FOUND。
register('./fix-esm-extensions.mjs', import.meta.url)
const { DynamicScheme, Hct, TonalPalette, Variant } = await import('@material/material-color-utilities')

/** 樱花粉莓果 BrandSeedColor（贴合 HRBUSTNekoHub Logo 配色），仅用于生成参考色调色板与 dim 派生 */
const SEED_HEX = '#C94A76'
const SEED = 0xffc94a76
/** 桌面端默认变体为「标准」tonal_spot，参考色板与之一致 */
const VARIANT = Variant.TONAL_SPOT
const SPEC_VERSION = '2025'
const PLATFORM = 'phone'
/** 正文文本的最低对比度（WCAG AA），仅用于生成后的体检报告 */
const MIN_TEXT_CONTRAST = 4.5

const here = dirname(fileURLToPath(import.meta.url))
const tokensDir = resolve(here, '../src/m3/tokens')

/* ------------------------------------------------------------------ colors */

/** 樱花粉嫩 LightColorScheme（贴合猫娘 Logo 配色，保证 WCAG AA 对比度） */
const LIGHT = {
  primary: '#C24670',
  onPrimary: '#FFFFFF',
  primaryContainer: '#FFD9E5',
  onPrimaryContainer: '#3E0820',
  inversePrimary: '#FFB1C8',
  primaryFixed: '#FFD9E5',
  primaryFixedDim: '#FFB1C8',
  onPrimaryFixed: '#3E0820',
  onPrimaryFixedVariant: '#8E254C',
  secondary: '#755661',
  onSecondary: '#FFFFFF',
  secondaryContainer: '#FCE0EA',
  onSecondaryContainer: '#2B151E',
  secondaryFixed: '#FCE0EA',
  secondaryFixedDim: '#E4BDCB',
  onSecondaryFixed: '#2B151E',
  onSecondaryFixedVariant: '#5B3F49',
  tertiary: '#8E5246',
  onTertiary: '#FFFFFF',
  tertiaryContainer: '#FFE0D8',
  onTertiaryContainer: '#38100A',
  tertiaryFixed: '#FFE0D8',
  tertiaryFixedDim: '#F5B8AA',
  onTertiaryFixed: '#38100A',
  onTertiaryFixedVariant: '#6E3A30',
  error: '#BA1A1A',
  onError: '#FFFFFF',
  errorContainer: '#FFDAD6',
  onErrorContainer: '#93000A',
  background: '#FFF8FA',
  onBackground: '#24181D',
  surface: '#FFF8FA',
  surfaceDim: '#EBD9E0',
  surfaceBright: '#FFFFFF',
  surfaceContainerLowest: '#FFFFFF',
  surfaceContainerLow: '#FCEFF4',
  surfaceContainer: '#FFFDFE',
  surfaceContainerHigh: '#F7E3EC',
  surfaceContainerHighest: '#F0D6E2',
  onSurface: '#24181D',
  onSurfaceVariant: '#5B464E',
  outline: '#8A7079',
  outlineVariant: '#E8CBD6',
  inverseSurface: '#382A30',
  inverseOnSurface: '#FDEFF4',
  scrim: '#000000',
  shadow: '#000000',
  surfaceTint: '#C24670',
}

/** 夜间低调灰粉莓果 DarkColorScheme（降低饱和度与亮度，柔和护眼） */
const DARK = {
  primary: '#D49AAE',
  onPrimary: '#3A1925',
  primaryContainer: '#4E2C39',
  onPrimaryContainer: '#EED2DC',
  inversePrimary: '#C24670',
  primaryFixed: '#FFD9E5',
  primaryFixedDim: '#FFB1C8',
  onPrimaryFixed: '#3E0820',
  onPrimaryFixedVariant: '#8E254C',
  secondary: '#C0A4AE',
  onSecondary: '#2C1E23',
  secondaryContainer: '#2E2328',
  onSecondaryContainer: '#DECBD2',
  secondaryFixed: '#FCE0EA',
  secondaryFixedDim: '#E4BDCB',
  onSecondaryFixed: '#2B151E',
  onSecondaryFixedVariant: '#5B3F49',
  tertiary: '#CCA399',
  onTertiary: '#35201B',
  tertiaryContainer: '#462E29',
  onTertiaryContainer: '#E8CFC9',
  tertiaryFixed: '#FFE0D8',
  tertiaryFixedDim: '#F5B8AA',
  onTertiaryFixed: '#38100A',
  onTertiaryFixedVariant: '#6E3A30',
  error: '#E0968E',
  onError: '#4A1511',
  errorContainer: '#69221C',
  onErrorContainer: '#F5CFCB',
  background: '#110E10',
  onBackground: '#E2D6DB',
  surface: '#110E10',
  surfaceDim: '#110E10',
  surfaceBright: '#322B2F',
  surfaceContainerLowest: '#151214',
  surfaceContainerLow: '#181417',
  surfaceContainer: '#1D181B',
  surfaceContainerHigh: '#251F23',
  surfaceContainerHighest: '#2E272B',
  onSurface: '#E2D6DB',
  onSurfaceVariant: '#B5A5AC',
  outline: '#85757B',
  outlineVariant: '#362C31',
  inverseSurface: '#E2D6DB',
  inverseOnSurface: '#211B1E',
  scrim: '#000000',
  shadow: '#000000',
  surfaceTint: '#D49AAE',
}

/** CSS 变量名 → scheme getter 名（决定输出顺序） */
const ROLE_GETTERS = [
  ['primary', 'primary'],
  ['on-primary', 'onPrimary'],
  ['primary-container', 'primaryContainer'],
  ['on-primary-container', 'onPrimaryContainer'],
  ['primary-fixed', 'primaryFixed'],
  ['primary-fixed-dim', 'primaryFixedDim'],
  ['on-primary-fixed', 'onPrimaryFixed'],
  ['on-primary-fixed-variant', 'onPrimaryFixedVariant'],
  ['inverse-primary', 'inversePrimary'],
  ['secondary', 'secondary'],
  ['on-secondary', 'onSecondary'],
  ['secondary-container', 'secondaryContainer'],
  ['on-secondary-container', 'onSecondaryContainer'],
  ['secondary-fixed', 'secondaryFixed'],
  ['secondary-fixed-dim', 'secondaryFixedDim'],
  ['on-secondary-fixed', 'onSecondaryFixed'],
  ['on-secondary-fixed-variant', 'onSecondaryFixedVariant'],
  ['tertiary', 'tertiary'],
  ['on-tertiary', 'onTertiary'],
  ['tertiary-container', 'tertiaryContainer'],
  ['on-tertiary-container', 'onTertiaryContainer'],
  ['tertiary-fixed', 'tertiaryFixed'],
  ['tertiary-fixed-dim', 'tertiaryFixedDim'],
  ['on-tertiary-fixed', 'onTertiaryFixed'],
  ['on-tertiary-fixed-variant', 'onTertiaryFixedVariant'],
  ['error', 'error'],
  ['on-error', 'onError'],
  ['error-container', 'errorContainer'],
  ['on-error-container', 'onErrorContainer'],
  ['background', 'background'],
  ['on-background', 'onBackground'],
  ['surface', 'surface'],
  ['surface-dim', 'surfaceDim'],
  ['surface-bright', 'surfaceBright'],
  ['surface-container-lowest', 'surfaceContainerLowest'],
  ['surface-container-low', 'surfaceContainerLow'],
  ['surface-container', 'surfaceContainer'],
  ['surface-container-high', 'surfaceContainerHigh'],
  ['surface-container-highest', 'surfaceContainerHighest'],
  ['on-surface', 'onSurface'],
  ['on-surface-variant', 'onSurfaceVariant'],
  ['outline', 'outline'],
  ['outline-variant', 'outlineVariant'],
  ['inverse-surface', 'inverseSurface'],
  ['inverse-on-surface', 'inverseOnSurface'],
  ['scrim', 'scrim'],
  ['shadow', 'shadow'],
  ['surface-tint', 'surfaceTint'],
  // 以下 4 个是 M3 2025 spec 新增、BetterHRBUST Color.kt 未定义的角色，
  // 由对应色调色板派生（浅色 tone 30 / 深色 tone 80），不参与「一模一样」比对。
  ['primary-dim', 'primaryDim'],
  ['secondary-dim', 'secondaryDim'],
  ['tertiary-dim', 'tertiaryDim'],
  ['error-dim', 'errorDim'],
]

const DERIVED_DIM = {
  'primary-dim': 'primary',
  'secondary-dim': 'secondary',
  'tertiary-dim': 'tertiary',
  'error-dim': 'error',
}

function hex(argb) {
  const n = argb >>> 0
  return `#${(n & 0xffffff).toString(16).padStart(6, '0')}`
}

function channel(argb, shift) {
  const c = ((argb >>> shift) & 0xff) / 255
  return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4
}

function luminance(hexColor) {
  const argb = argbFromHex(hexColor)
  return 0.2126 * channel(argb, 16) + 0.7152 * channel(argb, 8) + 0.0722 * channel(argb, 0)
}

function argbFromHex(hexColor) {
  return 0xff000000 + parseInt(hexColor.replace('#', ''), 16)
}

function contrastRatio(a, b) {
  const la = luminance(a)
  const lb = luminance(b)
  const [hi, lo] = la > lb ? [la, lb] : [lb, la]
  return (hi + 0.05) / (lo + 0.05)
}

/** 由角色色构造色调色板，用于生成 dim 派生色 */
function paletteOf(hexColor) {
  return TonalPalette.fromInt(argbFromHex(hexColor))
}

const DERIVED = { light: {}, dark: {} }
for (const [cssName, role] of Object.entries(DERIVED_DIM)) {
  DERIVED.light[cssName] = hex(paletteOf(LIGHT[role]).tone(30))
  DERIVED.dark[cssName] = hex(paletteOf(DARK[role]).tone(80))
}

function roles(exact, derived) {
  const out = []
  for (const [cssName, getter] of ROLE_GETTERS) {
    const value = exact[getter] ?? derived[cssName]
    if (!value) continue
    out.push([cssName, value])
  }
  return out
}

const PALETTE_TONES = [
  0, 4, 6, 10, 12, 17, 20, 22, 24, 25, 30, 35, 40, 50, 60, 70, 80, 87, 90, 92, 94, 95, 96, 98, 99, 100,
]
const PALETTES = [
  ['primary', 'primaryPalette'],
  ['secondary', 'secondaryPalette'],
  ['tertiary', 'tertiaryPalette'],
  ['neutral', 'neutralPalette'],
  ['neutral-variant', 'neutralVariantPalette'],
  ['error', 'errorPalette'],
]

/** 参考色调色板：与桌面端默认 variant（tonal_spot）+ 品牌种子一致，仅供派生使用 */
const referenceScheme = new DynamicScheme({
  sourceColorHct: Hct.fromInt(SEED),
  variant: VARIANT,
  contrastLevel: 0,
  isDark: false,
  platform: PLATFORM,
  specVersion: SPEC_VERSION,
})

function palettes(scheme) {
  const out = []
  for (const [name, key] of PALETTES) {
    const palette = scheme[key]
    for (const tone of PALETTE_TONES) out.push([`${name}-${tone}`, hex(palette.tone(tone))])
  }
  return out
}

function block(selector, entries, indent = '  ') {
  const lines = entries.map(([name, value]) => `${indent}--md-${name}: ${value};`)
  return `${selector} {\n${lines.join('\n')}\n}`
}

const paletteEntries = palettes(referenceScheme).map(([name, value]) => [`ref-palette-${name}`, value])
const lightRoles = roles(LIGHT, DERIVED.light).map(([name, value]) => [`sys-color-${name}`, value])
const darkRoles = roles(DARK, DERIVED.dark).map(([name, value]) => [`sys-color-${name}`, value])

/* --------------------------------------------------- 语义成功 / 警告（复刻桌面端） */

/**
 * 复刻 BetterHRBUST desktop 的 harmonizeHue + harmonizedSemanticPalette：
 * 设计色相朝品牌种子色相轻度旋转（最大 ±14°），色阶取 HCT 固定 tone。
 * success: hue 152 / accent chroma 28 / container chroma 14
 * warning: hue 66  / accent chroma 44 / container chroma 24
 */
function sanitizeDegrees(deg) {
  return ((deg % 360) + 360) % 360
}

function harmonizeHue(designHue, sourceHue, maxShift) {
  const diff = ((sourceHue - designHue + 540) % 360) - 180
  let shift = Math.min(Math.abs(diff) * 0.42, maxShift)
  if (diff < 0) shift = -shift
  return sanitizeDegrees(designHue + shift)
}

const seedHct = Hct.fromInt(SEED)

function semanticPalette(designHue, accentChroma, containerChroma, dark) {
  const hue =
    seedHct.chroma >= 8 ? harmonizeHue(designHue, seedHct.hue, 14) : sanitizeDegrees(designHue)
  const accent = TonalPalette.fromHueAndChroma(hue, accentChroma)
  const soft = TonalPalette.fromHueAndChroma(hue, containerChroma)
  if (dark) {
    return {
      accent: hex(accent.tone(76)),
      onAccent: hex(accent.tone(16)),
      container: hex(soft.tone(21)),
      content: hex(soft.tone(88)),
    }
  }
  return {
    accent: hex(accent.tone(36)),
    onAccent: '#FFFFFF',
    container: hex(soft.tone(94)),
    content: hex(accent.tone(24)),
  }
}

const SEMANTICS = {
  success: [152, 28, 14],
  warning: [66, 44, 24],
}

function semanticRoles(dark) {
  const out = []
  for (const [name, [hue, accentChroma, containerChroma]] of Object.entries(SEMANTICS)) {
    const pal = semanticPalette(hue, accentChroma, containerChroma, dark)
    out.push([`sys-color-${name}`, pal.accent])
    out.push([`sys-color-on-${name}`, pal.onAccent])
    out.push([`sys-color-${name}-container`, pal.container])
    out.push([`sys-color-on-${name}-container`, pal.content])
  }
  return out
}

lightRoles.push(...semanticRoles(false))
darkRoles.push(...semanticRoles(true))

const colorCss = `/*!
 * 自动生成，请勿手改。
 * 生成命令：node scripts/gen-palette.mjs
 *
 * 角色色逐条照抄 BetterHRBUST desktop 的 LightColorScheme() / DarkColorScheme()
 * （D:\\.Resource\\Project\\BetterHRBUST\\desktop\\internal\\theme\\theme.go，与 Android Color.kt 1:1）。
 * 品牌种子色：${SEED_HEX}（BrandSeedColor）。参考色调色板按桌面端默认变体 tonal_spot 生成，仅用于派生。
 * primary/secondary/tertiary/error 的 dim 角色为 M3 2025 新增、Color.kt 未定义，由对应色板派生（浅 tone 30 / 深 tone 80）。
 */
${block(':root', [...paletteEntries, ...lightRoles])}

${block('[data-theme="dark"]', darkRoles)}
`

/* ------------------------------------------------------------------ motion */

/**
 * M3 Expressive 弹簧参数（来自 androidx.compose.material3 MotionScheme / ExpressiveMotionTokens）。
 * spatial 会过冲回弹，用于位置/尺寸/形状；effects 临界阻尼，用于颜色/透明度。
 */
const SPRINGS = {
  'spatial-fast': { damping: 0.6, stiffness: 800 },
  'spatial-default': { damping: 0.8, stiffness: 380 },
  'spatial-slow': { damping: 0.8, stiffness: 200 },
  'effects-fast': { damping: 1, stiffness: 3800 },
  'effects-default': { damping: 1, stiffness: 1600 },
  'effects-slow': { damping: 1, stiffness: 800 },
}

const MASS = 1
const SETTLE_EPSILON = 0.001
const MAX_DURATION_MS = 3000
const SAMPLES = 48

/** 阻尼弹簧从 0 到 1 的位移（质量 1，初速度 0） */
function springValue(tSeconds, { damping, stiffness }) {
  const w0 = Math.sqrt(stiffness / MASS)
  if (damping < 1) {
    const wd = w0 * Math.sqrt(1 - damping * damping)
    return (
      1 -
      Math.exp(-damping * w0 * tSeconds) *
        (Math.cos(wd * tSeconds) + ((damping * w0) / wd) * Math.sin(wd * tSeconds))
    )
  }
  return 1 - Math.exp(-w0 * tSeconds) * (1 + w0 * tSeconds)
}

function sampleSpring(spec) {
  let lastUnsettled = 0
  for (let ms = 1; ms <= MAX_DURATION_MS; ms += 1) {
    if (Math.abs(springValue(ms / 1000, spec) - 1) > SETTLE_EPSILON) lastUnsettled = ms
  }
  const duration = Math.min(MAX_DURATION_MS, lastUnsettled + 1)
  const points = []
  for (let i = 0; i <= SAMPLES; i += 1) {
    const t = (i / SAMPLES) * duration
    const value = i === 0 ? 0 : i === SAMPLES ? 1 : springValue(t / 1000, spec)
    points.push(value)
  }
  const stops = points
    .map((value, i) => {
      if (i === 0) return '0'
      if (i === SAMPLES) return '1'
      return `${Number(value.toFixed(4))} ${((i / SAMPLES) * 100).toFixed(2)}%`
    })
    .join(', ')
  return { duration, easing: `linear(${stops})` }
}

const springEntries = []
for (const [name, spec] of Object.entries(SPRINGS)) {
  const { duration, easing } = sampleSpring(spec)
  springEntries.push([`sys-motion-spring-${name}`, easing])
  springEntries.push([`sys-motion-spring-${name}-duration`, `${duration}ms`])
}

const EASINGS = [
  ['emphasized', 'cubic-bezier(0.2, 0, 0, 1)'],
  ['emphasized-decelerate', 'cubic-bezier(0.05, 0.7, 0.1, 1)'],
  ['emphasized-accelerate', 'cubic-bezier(0.3, 0, 0.8, 0.15)'],
  ['standard', 'cubic-bezier(0.2, 0, 0, 1)'],
  ['standard-decelerate', 'cubic-bezier(0, 0, 0, 1)'],
  ['standard-accelerate', 'cubic-bezier(0.3, 0, 1, 1)'],
  ['linear', 'linear'],
]

const DURATIONS = [
  ['short1', 50],
  ['short2', 100],
  ['short3', 150],
  ['short4', 200],
  ['medium1', 250],
  ['medium2', 300],
  ['medium3', 350],
  ['medium4', 400],
  ['long1', 450],
  ['long2', 500],
  ['long3', 550],
  ['long4', 600],
  ['extra-long1', 700],
  ['extra-long2', 800],
  ['extra-long3', 900],
  ['extra-long4', 1000],
]

const motionCss = `/*!
 * 自动生成，请勿手改。
 * 生成命令：node scripts/gen-palette.mjs
 * 弹簧参数：M3 Expressive MotionScheme（spatial 阻尼 0.6/0.8/0.8 + 刚度 800/380/200，
 * effects 临界阻尼 + 刚度 3800/1600/800），按 1ms 步长求解并采样为 CSS linear()。
 * linear() 需要 Chrome 113+ / Firefox 112+ / Safari 17.2+，不支持时回退到标准缓动。
 */
${block(':root', [
  ...springEntries,
  ...EASINGS.map(([name, value]) => [`sys-motion-easing-${name}`, value]),
  ...DURATIONS.map(([name, value]) => [`sys-motion-duration-${name}`, `${value}ms`]),
])}

/* 不支持 linear() 的浏览器：退回标准缓动，时长沿用弹簧的稳定时长 */
@supports not (transition-timing-function: linear(0, 1)) {
  :root {
${Object.keys(SPRINGS)
  .map((name) => `    --md-sys-motion-spring-${name}: var(--md-sys-motion-easing-standard);`)
  .join('\n')}
  }
}

/* 用户要求减少动效：所有弹簧与时长收敛为瞬时变化 */
@media (prefers-reduced-motion: reduce) {
  :root {
${Object.keys(SPRINGS)
  .flatMap((name) => [
    `    --md-sys-motion-spring-${name}: linear;`,
    `    --md-sys-motion-spring-${name}-duration: 1ms;`,
  ])
  .join('\n')}
  }
}
`

/* ------------------------------------------------------------------ write */

mkdirSync(tokensDir, { recursive: true })
writeFileSync(resolve(tokensDir, 'color.css'), colorCss, 'utf8')
writeFileSync(resolve(tokensDir, 'motion.css'), motionCss, 'utf8')

console.log(`✓ color.css  (${paletteEntries.length} palette + ${lightRoles.length} light / ${darkRoles.length} dark roles)`)
console.log(`✓ motion.css (${Object.keys(SPRINGS).length} springs)`)
console.log(`配色来源：BetterHRBUST desktop LightColorScheme / DarkColorScheme（${SEED_HEX}）`)
console.log(
  `派生的 dim 角色：浅色 ${Object.entries(DERIVED.light)
    .map(([k, v]) => `${k}=${v}`)
    .join(' ')}；深色 ${Object.entries(DERIVED.dark)
    .map(([k, v]) => `${k}=${v}`)
    .join(' ')}`,
)

const CONTRAST_PAIRS = [
  ['onPrimary', 'primary'],
  ['onPrimaryContainer', 'primaryContainer'],
  ['onSecondary', 'secondary'],
  ['onSecondaryContainer', 'secondaryContainer'],
  ['onTertiary', 'tertiary'],
  ['onTertiaryContainer', 'tertiaryContainer'],
  ['onError', 'error'],
  ['onErrorContainer', 'errorContainer'],
  ['onSurface', 'surface'],
  ['onSurface', 'surfaceContainer'],
  ['onSurfaceVariant', 'surface'],
  ['onSurfaceVariant', 'surfaceContainerLow'],
  ['outline', 'surface'],
  ['primary', 'surface'],
]
for (const [label, exact] of [
  ['浅色', LIGHT],
  ['深色', DARK],
]) {
  const rows = CONTRAST_PAIRS.map(([fg, bg]) => {
    const ratio = contrastRatio(exact[fg], exact[bg])
    return `${fg}/${bg} ${ratio.toFixed(2)}${ratio < MIN_TEXT_CONTRAST ? ' ⚠' : ''}`
  })
  console.log(`${label}对比度：${rows.join(' · ')}`)
}
