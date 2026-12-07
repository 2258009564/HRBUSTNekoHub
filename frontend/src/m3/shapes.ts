/**
 * M3E 装饰形状（M3 shape library 的子集），用 clip-path 实现。
 * 需要更多形状时在这里追加即可。
 */
function star(points: number, innerRatio: number) {
  const stops: string[] = []
  const total = points * 2
  for (let i = 0; i < total; i += 1) {
    const angle = (i / total) * Math.PI * 2 - Math.PI / 2
    const radius = i % 2 === 0 ? 50 : 50 * innerRatio
    stops.push(
      `${(50 + radius * Math.cos(angle)).toFixed(2)}% ${(50 + radius * Math.sin(angle)).toFixed(2)}%`,
    )
  }
  return `polygon(${stops.join(', ')})`
}

export const SHAPES = {
  circle: 'circle(50% at 50% 50%)',
  pill: 'inset(0 round 9999px)',
  arch: 'inset(0 round 50% 50% 0 0)',
  leaf: 'inset(0 round 0 50% 0 50%)',
  diamond: 'polygon(50% 0%, 100% 50%, 50% 100%, 0% 50%)',
  hexagon: 'polygon(25% 0%, 75% 0%, 100% 50%, 75% 100%, 25% 100%, 0% 50%)',
  scallop: star(12, 0.86),
  cookie: star(9, 0.72),
  burst: star(16, 0.8),
} as const

export type MShapeName = keyof typeof SHAPES
