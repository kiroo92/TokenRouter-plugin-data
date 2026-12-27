// landingTerrain.ts paints the snow peak behind the custom home page's routing scene.
// A noise height field is projected column by column and hill shaded, so the page
// needs no image asset and the drawing follows the light or dark theme.

type RGB = [number, number, number]

// PALETTES hold shadowed snow, lit snow and haze colors for each theme.
const PALETTES: Record<'light' | 'dark', { shadow: RGB; lit: RGB; haze: RGB }> = {
  light: { shadow: [148, 170, 204], lit: [254, 254, 255], haze: [240, 240, 240] },
  dark: { shadow: [20, 30, 44], lit: [96, 124, 156], haze: [16, 20, 28] },
}

// MAX_RENDER_WIDTH bounds the projection cost; wider canvases are stretched by CSS.
const MAX_RENDER_WIDTH = 720
// SLICE_MS is the projection time spent per frame, leaving room for input and animation.
const SLICE_MS = 8

const hash = (x: number, y: number) => {
  const value = Math.sin(x * 127.1 + y * 311.7) * 43758.5453
  return value - Math.floor(value)
}

const noise = (x: number, y: number) => {
  const xi = Math.floor(x)
  const yi = Math.floor(y)
  const fx = x - xi
  const fy = y - yi
  const u = fx * fx * (3 - 2 * fx)
  const v = fy * fy * (3 - 2 * fy)
  const a = hash(xi, yi)
  const b = hash(xi + 1, yi)
  const c = hash(xi, yi + 1)
  const d = hash(xi + 1, yi + 1)
  return a + (b - a) * u + (c - a) * v + (a - b - c + d) * u * v
}

/** ridged sums octaves of folded noise into sharp crests. */
const ridged = (x: number, y: number) => {
  let sum = 0
  let amplitude = 0.5
  let weight = 1
  for (let octave = 0; octave < 5; octave++) {
    let value = 1 - Math.abs(noise(x, y) * 2 - 1)
    value *= value * weight
    weight = Math.min(1, value * 2)
    sum += value * amplitude
    x *= 2.03
    y *= 2.03
    amplitude *= 0.47
  }
  return sum
}

/** height combines a main summit and two shoulders with ridge detail. */
const height = (x: number, z: number) => {
  const peak = (cx: number, cz: number, radius: number, top: number) =>
    top * Math.pow(Math.max(0, 1 - Math.hypot(x - cx, (z - cz) * 1.3) / radius), 1.35)
  const base = Math.max(
    peak(0.04, 2.2, 1.35, 1),
    peak(-0.95, 2.5, 0.8, 0.5),
    peak(0.98, 2.4, 0.85, 0.56),
  )
  return base * (0.66 + 0.52 * ridged(x * 2.4 + 7, z * 2.4 + 3))
}

/**
 * paintTerrain redraws the canvas at its current layout size over several frames.
 * The previous drawing stays visible until the new one is complete. The returned
 * function abandons an unfinished painting.
 */
export function paintTerrain(canvas: HTMLCanvasElement, theme: 'light' | 'dark'): () => void {
  let frame = 0
  const cancel = () => window.cancelAnimationFrame(frame)
  const shrink = Math.min(1, MAX_RENDER_WIDTH / (canvas.clientWidth || 1))
  const width = Math.round(canvas.clientWidth * shrink)
  const rows = Math.round(canvas.clientHeight * shrink)
  if (!width || !rows) return cancel
  const context = canvas.getContext('2d')
  if (!context) return cancel

  const palette = PALETTES[theme]
  const image = context.createImageData(width, rows)
  const horizon = rows * 0.84
  const focal = rows * 0.98
  const step = 0.006
  const paintColumn = (column: number) => {
    const offset = (column - width * 0.54) / (width * 0.44)
    const edgeFade = Math.min(1, column / (width * 0.22))
    let top = rows
    // March from near to far; only terrain rising above earlier samples is visible.
    for (let z = 1.15; z < 3.4; z += step) {
      const x = (offset * 1.05 * z) / 2.2
      const y = height(x, z)
      const screenY = Math.max(0, Math.round(horizon - (y * focal) / (z * 0.62)))
      if (screenY >= top || y < 0.012) continue
      const normalX = (height(x - step, z) - height(x + step, z)) / (2 * step)
      const normalZ = (height(x, z - step) - height(x, z + step)) / (2 * step)
      const facing =
        (-0.72 * normalX + 0.5 + 0.34 * normalZ) / Math.hypot(normalX, 1, normalZ) / 1.02
      const lit = Math.min(1, Math.max(0, (facing - 0.25) * 1.5))
      const haze = Math.min(0.6, Math.max(0, (z - 1.8) * 0.4))
      const color = palette.shadow.map((shade, channel) => {
        const surface = shade + (palette.lit[channel]! - shade) * lit
        return surface + (palette.haze[channel]! - surface) * haze
      })
      for (let row = screenY; row < top; row++) {
        const baseFade = Math.min(1, Math.max(0, (horizon - row) / (rows * 0.2)))
        const index = (row * width + column) * 4
        image.data.set([color[0]!, color[1]!, color[2]!, 215 * baseFade * edgeFade], index)
      }
      top = screenY
    }
  }

  let column = 0
  const paintSlice = () => {
    const deadline = performance.now() + SLICE_MS
    while (column < width && performance.now() < deadline) paintColumn(column++)
    if (column < width) {
      frame = window.requestAnimationFrame(paintSlice)
      return
    }
    // Resizing clears a canvas, so dimensions change only when the image is ready.
    canvas.width = width
    canvas.height = rows
    context.putImageData(image, 0, 0)
  }
  frame = window.requestAnimationFrame(paintSlice)
  return cancel
}
