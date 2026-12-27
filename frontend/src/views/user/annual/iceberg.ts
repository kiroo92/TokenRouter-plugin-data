// iceberg.ts describes the cache scene's iceberg in unit coordinates and finds
// where a horizontal cut leaves a given share of its area above.

export const BERG_OUTLINE = [
  [0, 0],
  [0.12, 0.1],
  [0.2, 0.07],
  [0.34, 0.21],
  [0.5, 0.29],
  [0.66, 0.45],
  [0.94, 0.58],
  [0.82, 0.77],
  [0.54, 0.9],
  [0.08, 1],
  [-0.36, 0.94],
  [-0.74, 0.8],
  [-0.96, 0.6],
  [-0.72, 0.44],
  [-0.54, 0.29],
  [-0.32, 0.21],
  [-0.17, 0.08],
]
// The shaded right face: the outline's right edge closed by an inner ridge.
export const BERG_RIDGE = [...BERG_OUTLINE.slice(0, 10), [0.24, 0.62]]

const SLICES = 400

function sliceWidth(y: number) {
  const xs: number[] = []
  BERG_OUTLINE.forEach(([x1, y1], i) => {
    const [x2, y2] = BERG_OUTLINE[(i + 1) % BERG_OUTLINE.length]
    if ((y1 <= y && y2 > y) || (y2 <= y && y1 > y)) xs.push(x1 + ((y - y1) / (y2 - y1)) * (x2 - x1))
  })
  xs.sort((a, b) => a - b)
  let width = 0
  for (let i = 0; i + 1 < xs.length; i += 2) width += xs[i + 1] - xs[i]
  return width
}

// Cumulative area share from the tip downwards, one entry per slice.
const AREA: number[] = []
for (let i = 0, total = 0; i < SLICES; i++) {
  total += sliceWidth((i + 0.5) / SLICES)
  AREA.push(total)
}

/** cutDepth returns the unit depth above which the requested area share lies. */
export function cutDepth(share: number): number {
  if (share <= 0) return 0
  const row = AREA.findIndex((area) => area / AREA[SLICES - 1] >= share)
  return row < 0 ? 1 : (row + 1) / SLICES
}
