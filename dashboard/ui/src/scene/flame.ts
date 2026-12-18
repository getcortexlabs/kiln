type P = [number, number]

function smooth(points: P[]) {
  let d = `M${points[0][0].toFixed(1)} ${points[0][1].toFixed(1)}`
  for (let i = 0; i < points.length - 1; i++) {
    const a = points[Math.max(0, i - 1)]
    const b = points[i]
    const c = points[i + 1]
    const e = points[Math.min(points.length - 1, i + 2)]
    const x1 = b[0] + (c[0] - a[0]) / 6
    const y1 = b[1] + (c[1] - a[1]) / 6
    const x2 = c[0] - (e[0] - b[0]) / 6
    const y2 = c[1] - (e[1] - b[1]) / 6
    d += `C${x1.toFixed(1)} ${y1.toFixed(1)} ${x2.toFixed(1)} ${y2.toFixed(1)} ${c[0].toFixed(1)} ${c[1].toFixed(1)}`
  }
  return d
}

export interface Blaze {
  x: number
  y: number
  width: number
  height: number
  lean: number
  time: number
  phase: number
  wild: number
}

const steps = 8

export function flame({ x, y, width, height, lean, time, phase, wild }: Blaze) {
  const left: P[] = []
  const right: P[] = []
  for (let i = 0; i <= steps; i++) {
    const u = i / steps
    const belly = Math.sqrt(u * 0.9 + 0.1) * Math.pow(1 - u, 0.82) * 1.5
    const sway = lean * Math.pow(u, 1.5) + Math.sin(time * 3.1 + phase - u * 4.2) * u * width * 0.2 * wild
    const l = 1 + Math.sin(time * 5.3 + phase * 2 - u * 7) * 0.16 * wild * u
    const r = 1 + Math.sin(time * 4.7 + phase * 3 + 1.7 - u * 6) * 0.16 * wild * u
    const py = y - u * height
    left.push([x + sway - width * belly * l, py])
    right.unshift([x + sway + width * belly * r, py])
  }
  const base: P[] = [...left, ...right]
  return `${smooth(base)}Q${x} ${y + width * 0.55} ${left[0][0].toFixed(1)} ${left[0][1].toFixed(1)}Z`
}
