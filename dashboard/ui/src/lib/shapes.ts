export interface Shape {
  body: string
  rim: [number, number, number]
  band: [number, number]
}

export const shapes: Shape[] = [
  { body: 'M15 9h18c0 5 8 9 8 19 0 9-6 15-12 15H19C13 43 7 37 7 28c0-10 8-14 8-19z', rim: [24, 9, 10], band: [23, 29] },
  { body: 'M8 18h32c0 14-5 25-11 25H19C13 43 8 32 8 18z', rim: [24, 18, 16], band: [24, 29] },
  { body: 'M18 5h12v11c6 3 10 8 10 15 0 8-5 12-11 12H19C13 43 8 39 8 31c0-7 4-12 10-15z', rim: [24, 5, 6.6], band: [25, 31] },
  { body: 'M12 12h24l-3 28c0 2-2 3-4 3H19c-2 0-4-1-4-3z', rim: [24, 12, 12.6], band: [20, 26] },
  { body: 'M13 14h22c5 4 7 9 7 14 0 9-7 15-13 15H19C13 43 6 37 6 28c0-5 2-10 7-14z', rim: [24, 14, 11.6], band: [26, 32] },
]

export function hash(n: number | string) {
  let h = 2166136261
  for (const c of String(n)) h = Math.imul(h ^ c.charCodeAt(0), 16777619)
  return (h ^ (h >>> 13)) >>> 0
}

export function drip(width: number, seed: number, base: number, reach: number) {
  let h = hash(seed) || 1
  const next = () => {
    h = Math.imul(h ^ (h >>> 15), 2246822519) >>> 0
    return (h % 1000) / 1000
  }
  let x = 0
  let d = `M0 -2V${base}`
  while (x < width) {
    const gap = 10 + next() * 26
    const w = 11 + next() * 9
    const len = base + 3 + next() * reach
    const r = w / 2
    const dip = 2 + next() * 4
    d += `C${x + gap * 0.4} ${base - dip} ${x + gap * 0.6} ${base - dip} ${x + gap} ${base + 3}`
    d += `L${x + gap} ${len}a${r} ${r} 0 0 0 ${w} 0L${x + gap + w} ${base + 3}`
    x += gap + w
  }
  return `${d}L${x} -2Z`
}
