// view.ts maps the browser window onto the report's design canvas. Desktop keeps
// at least 1200x900 units so wide and narrow windows never crop text; portrait
// screens use a 390 unit wide canvas. The canvas is then scaled to the window.

import { onBeforeUnmount, onMounted, shallowRef } from 'vue'

export interface View {
  W: number // Canvas width in design units.
  H: number // Canvas height in design units.
  m: boolean // Portrait layout.
  scale: number // Design units to CSS pixels.
  left: number // Horizontal offset when a short screen letterboxes the canvas.
}

export function measure(width: number, height: number): View {
  const w = width || 1440
  const h = height || 900
  const m = w / h <= 1
  const W = m ? 390 : Math.max(1200, (900 * w) / h)
  const H = m ? Math.max(660, (W * h) / w) : (W * h) / w
  const scale = Math.min(w / W, h / H)
  return { W, H, m, scale, left: (w - W * scale) / 2 }
}

export function useView() {
  const view = shallowRef(measure(window.innerWidth, window.innerHeight))
  const update = () => {
    view.value = measure(window.innerWidth, window.innerHeight)
  }
  onMounted(() => window.addEventListener('resize', update))
  onBeforeUnmount(() => window.removeEventListener('resize', update))
  return view
}
