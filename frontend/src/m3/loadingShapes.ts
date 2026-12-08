/**
 * Material Design 3 Expressive (M3E) LoadingIndicator 矢量形状与弹簧物理引擎。
 *
 * 严格对标 androidx.compose.material3.LoadingIndicator / MaterialShapes 规范：
 * - 不确定态 7 形状序列：SoftBurst -> Cookie9Sided -> Pentagon -> Pill -> Sunny -> Cookie4Sided -> Oval
 * - 确定态 2 形状序列：Circle -> SoftBurst
 * - 弹簧物理参数：stiffness = 200, dampingRatio = 0.6（欠阻尼弹性过冲）
 * - 节拍与旋转：每 650ms 切换一个目标形状，每次形变伴随 90° 步进旋转，叠加 4666ms 一周的连续旋转
 */

export interface Point2D {
  x: number
  y: number
}

export interface PolarSampledShape {
  name: string
  points: Point2D[]
}

export const M3E_MORPH_INTERVAL_MS = 650
export const M3E_FULL_ROTATION_MS = 4666
export const M3E_QUARTER_ROTATION_DEG = 90
export const M3E_ACTIVE_TO_CONTAINER_RATIO = 38 / 48

const SAMPLE_COUNT = 96

/**
 * 在封闭多边形顶点上按圆角半径生成连续圆弧过渡轮廓，再按极角均匀采样为同构顶点表。
 * 所有 M3E 指示器形状均关于原点星形单值（star-shaped），因此按相同极角序列采样后
 * 可保证任意两形状之间插值（含弹簧过冲）完全平滑且不发生自交扭曲。
 */
function buildRoundedPolygonContour(vertices: Point2D[], cornerRatio: number, subSteps = 10): Point2D[] {
  const n = vertices.length
  const contour: Point2D[] = []

  for (let i = 0; i < n; i += 1) {
    const prev = vertices[(i - 1 + n) % n]!
    const curr = vertices[i]!
    const next = vertices[(i + 1) % n]!

    const v1x = prev.x - curr.x
    const v1y = prev.y - curr.y
    const v2x = next.x - curr.x
    const v2y = next.y - curr.y

    const len1 = Math.hypot(v1x, v1y)
    const len2 = Math.hypot(v2x, v2y)
    if (len1 < 1e-6 || len2 < 1e-6) {
      contour.push(curr)
      continue
    }

    const u1x = v1x / len1
    const u1y = v1y / len1
    const u2x = v2x / len2
    const u2y = v2y / len2

    const cut = Math.min(len1, len2) * 0.48 * Math.min(1, Math.max(0.02, cornerRatio))
    const pStart: Point2D = { x: curr.x + u1x * cut, y: curr.y + u1y * cut }
    const pEnd: Point2D = { x: curr.x + u2x * cut, y: curr.y + u2y * cut }

    for (let s = 0; s <= subSteps; s += 1) {
      const t = s / subSteps
      const mt = 1 - t
      // 二次贝塞尔角圆滑逼近（切线在 pStart/pEnd 处严格共线，曲率平滑）
      contour.push({
        x: mt * mt * pStart.x + 2 * mt * t * curr.x + t * t * pEnd.x,
        y: mt * mt * pStart.y + 2 * mt * t * curr.y + t * t * pEnd.y,
      })
    }
  }

  return contour
}

function starVertices(
  lobes: number,
  innerRadius: number,
  startAngle = -Math.PI / 2,
): Point2D[] {
  const pts: Point2D[] = []
  const total = lobes * 2
  for (let i = 0; i < total; i += 1) {
    const angle = startAngle + (i / total) * Math.PI * 2
    const r = i % 2 === 0 ? 1 : innerRadius
    pts.push({ x: r * Math.cos(angle), y: r * Math.sin(angle) })
  }
  return pts
}

function regularPolygonVertices(sides: number, startAngle = -Math.PI / 2): Point2D[] {
  const pts: Point2D[] = []
  for (let i = 0; i < sides; i += 1) {
    const angle = startAngle + (i / sides) * Math.PI * 2
    pts.push({ x: Math.cos(angle), y: Math.sin(angle) })
  }
  return pts
}

function normalizeAndSampleByPolarAngle(contour: Point2D[]): Point2D[] {
  let maxR = 0
  for (const pt of contour) {
    const r = Math.hypot(pt.x, pt.y)
    if (r > maxR) maxR = r
  }
  const scale = maxR > 1e-6 ? 1 / maxR : 1
  const scaled = contour.map((pt) => ({ x: pt.x * scale, y: pt.y * scale }))

  const sampled: Point2D[] = []
  const n = scaled.length

  for (let k = 0; k < SAMPLE_COUNT; k += 1) {
    const theta = -Math.PI / 2 + (k / SAMPLE_COUNT) * Math.PI * 2
    const dx = Math.cos(theta)
    const dy = Math.sin(theta)

    let bestR = 0
    for (let i = 0; i < n; i += 1) {
      const a = scaled[i]!
      const b = scaled[(i + 1) % n]!
      const sx = b.x - a.x
      const sy = b.y - a.y
      // 解射线 t*(dx, dy) = a + u*(sx, sy)
      const denom = dx * (-sy) - dy * (-sx)
      if (Math.abs(denom) < 1e-9) continue
      const u = (dx * a.y - dy * a.x) / denom
      if (u < -1e-5 || u > 1 + 1e-5) continue
      const t = (a.x * (-sy) - a.y * (-sx)) / denom
      if (t > bestR) bestR = t
    }
    sampled.push({ x: bestR * dx, y: bestR * dy })
  }
  return sampled
}

function sampleEllipse(rx: number, ry: number): Point2D[] {
  const contour: Point2D[] = []
  const steps = 180
  for (let i = 0; i < steps; i += 1) {
    const theta = -Math.PI / 2 + (i / steps) * Math.PI * 2
    contour.push({ x: rx * Math.cos(theta), y: ry * Math.sin(theta) })
  }
  return normalizeAndSampleByPolarAngle(contour)
}

function samplePill(rx: number, ry: number): Point2D[] {
  // 水平胶囊（width = 2*rx, height = 2*ry, rx > ry）
  const r = ry
  const flatHalf = Math.max(0, rx - r)
  const contour: Point2D[] = []
  const arcSteps = 32
  // 右侧半圆（-90° -> +90°）
  for (let i = 0; i <= arcSteps; i += 1) {
    const a = -Math.PI / 2 + (i / arcSteps) * Math.PI
    contour.push({ x: flatHalf + r * Math.cos(a), y: r * Math.sin(a) })
  }
  // 左侧半圆（+90° -> +270°）
  for (let i = 0; i <= arcSteps; i += 1) {
    const a = Math.PI / 2 + (i / arcSteps) * Math.PI
    contour.push({ x: -flatHalf + r * Math.cos(a), y: r * Math.sin(a) })
  }
  return normalizeAndSampleByPolarAngle(contour)
}

export const M3E_SHAPES = {
  SoftBurst: {
    name: 'SoftBurst',
    points: normalizeAndSampleByPolarAngle(buildRoundedPolygonContour(starVertices(10, 0.68), 0.72, 10)),
  },
  Cookie9Sided: {
    name: 'Cookie9Sided',
    points: normalizeAndSampleByPolarAngle(buildRoundedPolygonContour(starVertices(9, 0.78), 0.92, 10)),
  },
  Pentagon: {
    name: 'Pentagon',
    points: normalizeAndSampleByPolarAngle(buildRoundedPolygonContour(regularPolygonVertices(5), 0.56, 14)),
  },
  Pill: {
    name: 'Pill',
    points: samplePill(1, 0.62),
  },
  Sunny: {
    name: 'Sunny',
    points: normalizeAndSampleByPolarAngle(buildRoundedPolygonContour(starVertices(8, 0.74), 0.52, 10)),
  },
  Cookie4Sided: {
    name: 'Cookie4Sided',
    points: normalizeAndSampleByPolarAngle(
      buildRoundedPolygonContour(starVertices(4, 0.68, -Math.PI / 4), 0.92, 14),
    ),
  },
  Oval: {
    name: 'Oval',
    points: sampleEllipse(1, 0.72),
  },
  Circle: {
    name: 'Circle',
    points: sampleEllipse(1, 1),
  },
} as const satisfies Record<string, PolarSampledShape>

export const INDETERMINATE_SHAPES: readonly PolarSampledShape[] = [
  M3E_SHAPES.SoftBurst,
  M3E_SHAPES.Cookie9Sided,
  M3E_SHAPES.Pentagon,
  M3E_SHAPES.Pill,
  M3E_SHAPES.Sunny,
  M3E_SHAPES.Cookie4Sided,
  M3E_SHAPES.Oval,
]

export const DETERMINATE_SHAPES: readonly PolarSampledShape[] = [
  M3E_SHAPES.Circle,
  M3E_SHAPES.SoftBurst,
]

/**
 * 二阶欠阻尼弹簧解析解（stiffness = 200, dampingRatio = 0.6），
 * 与 androidx.compose.material3.LoadingIndicator.kt 动画弹簧一致。
 */
export function solveMorphSpring(elapsedSec: number, stiffness = 200, dampingRatio = 0.6): number {
  if (elapsedSec <= 0) return 0
  const wn = Math.sqrt(stiffness)
  const wd = wn * Math.sqrt(Math.max(1e-6, 1 - dampingRatio * dampingRatio))
  const decay = Math.exp(-dampingRatio * wn * elapsedSec)
  const sinTerm = (dampingRatio / Math.sqrt(Math.max(1e-6, 1 - dampingRatio * dampingRatio))) * Math.sin(wd * elapsedSec)
  const val = 1 - decay * (Math.cos(wd * elapsedSec) + sinTerm)
  // 在接近稳态时轻微收敛，避免 650ms 边界处出现微弱跳变
  return elapsedSec >= 0.62 ? 1 + (val - 1) * Math.max(0, (0.65 - elapsedSec) / 0.03) : val
}

/**
 * 把两个同构采样形状按插值比例 t（支持弹簧过冲）合成为闭环 C1 平滑三次贝塞尔 SVG path。
 * 视口坐标系以 (0, 0) 为圆心，radius 为最大外接半径（默认 39.58 对应 48dp 中的 38dp）。
 */
export function buildMorphedSvgPath(
  from: PolarSampledShape,
  to: PolarSampledShape,
  t: number,
  radius = 39.583,
): string {
  const n = from.points.length
  const pts = new Array<Point2D>(n)
  const omt = 1 - t

  for (let i = 0; i < n; i += 1) {
    const a = from.points[i]!
    const b = to.points[i]!
    pts[i] = {
      x: (omt * a.x + t * b.x) * radius,
      y: (omt * a.y + t * b.y) * radius,
    }
  }

  // Catmull-Rom 闭环切线转三次贝塞尔（tension = 1/6）
  const p0 = pts[0]!
  let d = `M ${p0.x.toFixed(2)} ${p0.y.toFixed(2)}`
  const factor = 1 / 6

  for (let i = 0; i < n; i += 1) {
    const pm1 = pts[(i - 1 + n) % n]!
    const p1 = pts[i]!
    const p2 = pts[(i + 1) % n]!
    const p3 = pts[(i + 2) % n]!

    const c1x = p1.x + (p2.x - pm1.x) * factor
    const c1y = p1.y + (p2.y - pm1.y) * factor
    const c2x = p2.x - (p3.x - p1.x) * factor
    const c2y = p2.y - (p3.y - p1.y) * factor

    d += ` C ${c1x.toFixed(2)} ${c1y.toFixed(2)}, ${c2x.toFixed(2)} ${c2y.toFixed(2)}, ${p2.x.toFixed(2)} ${p2.y.toFixed(2)}`
  }

  return `${d} Z`
}
