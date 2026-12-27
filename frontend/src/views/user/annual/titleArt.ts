// titleArt.ts describes the costume each title puts on the bear. Shapes are plain
// path data in the bear's 1024 grid so the canvas share card can paint them
// without a DOM.

import { COLOR, HEAD, SLEEPING_EYE } from '@/components/annual/bear'
import type { TitleId } from './titles'

export interface Shape {
  d: string
  fill?: string
  stroke?: string
  width?: number
  alpha?: number
  dash?: number[]
  clip?: string // Path that bounds the shape, used to wrap items around the head.
}

export interface TitleArt {
  art: string // Card illustration background.
  page: string // Page background behind the card.
  eye: 'open' | 'closed' | 'none'
  back: Shape[]
  front: Shape[]
}

const circle = (x: number, y: number, r: number) =>
  `M${x - r} ${y}a${r} ${r} 0 1 0 ${2 * r} 0a${r} ${r} 0 1 0 ${-2 * r} 0Z`
const box = (x: number, y: number, w: number, h: number, r: number) =>
  `M${x + r} ${y}h${w - 2 * r}a${r} ${r} 0 0 1 ${r} ${r}v${h - 2 * r}a${r} ${r} 0 0 1 ${-r} ${r}h${2 * r - w}a${r} ${r} 0 0 1 ${-r} ${-r}v${2 * r - h}a${r} ${r} 0 0 1 ${r} ${-r}Z`
const spark = (x: number, y: number, r: number) =>
  `M${x} ${y - r}Q${x} ${y} ${x + r} ${y}Q${x} ${y} ${x} ${y + r}Q${x} ${y} ${x - r} ${y}Q${x} ${y} ${x} ${y - r}Z`
const fill = (d: string, color: string, extra: Partial<Shape> = {}): Shape => ({
  d,
  fill: color,
  ...extra,
})
const line = (d: string, color: string, width: number, extra: Partial<Shape> = {}): Shape => ({
  d,
  stroke: color,
  width,
  ...extra,
})

const rays = Array.from({ length: 12 }, (_, i) => {
  const a = (i * Math.PI) / 6
  const at = (r: number) => `${560 + Math.cos(a) * r} ${520 + Math.sin(a) * r}`
  return `M${at(470)}L${at(560)}`
}).join('')
const scarf = 'M830 290C720 480 700 700 790 960'

const { blue, cream, navy, ice, sun, deep, coral, glow } = COLOR

export const TITLE_ART: Record<TitleId, TitleArt> = {
  icebreaker: {
    art: blue,
    page: deep,
    eye: 'open',
    back: [
      fill('M-40 620L150 330L260 470L330 400L460 620Z', ice, { alpha: 0.6 }),
      fill(spark(930, 110, 34) + spark(120, 150, 24), cream),
    ],
    front: [
      line('M525 250L570 335L525 390L585 460', blue, 18),
      line('M570 335L640 350', blue, 14),
      fill('M-300 960q180-70 360 0t360 0t360 0t360 0V1400H-300Z', deep),
      line('M560 120l-30-90M700 110l20-95M850 140l70-70', ice, 26),
    ],
  },
  daylight: {
    art: sun,
    page: blue,
    eye: 'open',
    back: [fill(circle(560, 520, 420), glow), line(rays, cream, 40)],
    front: [
      line('M372 415L440 400', navy, 16),
      fill(box(95, 690, 190, 190, 34), blue),
      line('M285 735q75 0 70 55t-72 50', blue, 30),
      line('M140 650q-30-40 0-80M200 650q-30-40 0-80', cream, 20),
    ],
  },
  voyager: {
    art: blue,
    page: navy,
    eye: 'open',
    back: [
      fill('M0 940L250 620L420 820L600 560L900 940Z', ice, { alpha: 0.5 }),
      fill(
        'M180 710L250 620L320 704L285 690L250 725L215 690ZM520 665L600 560L690 672L645 655L605 700L562 655Z',
        cream,
      ),
    ],
    front: [
      line(scarf, coral, 165, { clip: HEAD }),
      line(scarf, cream, 165, { clip: HEAD, dash: [40, 110], alpha: 0.55 }),
      fill('M740 660C880 640 980 560 1160 580L1180 730C1010 720 900 820 760 830Z', coral),
      line('M1170 605l80-10M1176 650l80-4M1182 698l80 4', coral, 22),
      fill(circle(770, 745, 92), coral),
    ],
  },
  glutton: {
    art: ice,
    page: blue,
    eye: 'open',
    back: [
      line('M30 860q90-60 180 0t180 0', cream, 26),
      line('M40 940q90-60 180 0t180 0', cream, 26),
    ],
    front: [
      fill('M70 640C150 550 290 560 370 650C290 740 150 750 70 640Z', blue),
      fill('M340 650L450 570L430 650L450 730Z', blue),
      fill(circle(135, 625, 16), cream),
      line('M215 585q30 65 0 130', ice, 14),
    ],
  },
  nightwatch: {
    art: navy,
    page: blue,
    eye: 'open',
    back: [
      fill(
        spark(130, 120, 46) +
          spark(360, 70, 26) +
          spark(110, 640, 30) +
          spark(900, 80, 40) +
          spark(220, 830, 22),
        cream,
      ),
    ],
    front: [
      fill('M500 290L-40 40L-40 420Z', sun, { alpha: 0.35 }),
      line('M470 320C570 255 660 262 745 300', coral, 36),
      fill(circle(500, 300, 62), coral),
      fill(circle(500, 300, 34), sun),
    ],
  },
  earlybird: {
    art: coral,
    page: navy,
    eye: 'open',
    back: [fill(circle(230, 250, 230), sun), fill(circle(230, 250, 150), glow)],
    front: [
      fill(box(90, 660, 200, 200, 36), blue),
      line('M286 705q80 0 72 62t-76 54', blue, 32),
      line('M108 720h164', cream, 24),
      line('M150 615q-30-40 0-80M235 615q-30-40 0-80', cream, 20),
    ],
  },
  weekender: {
    art: blue,
    page: deep,
    eye: 'none',
    back: [fill(circle(180, 200, 110), sun)],
    front: [
      fill(box(296, 404, 225, 122, 52), navy),
      line('M300 440L205 428', navy, 22),
      line('M515 442C610 400 670 350 725 300', navy, 22),
      line('M335 436l62 0', ice, 18),
      fill('M560 270L700 30L780 265Z', coral),
      fill(circle(700, 32, 38), sun),
      line('M600 200l135 20M640 135l95 14', cream, 18),
    ],
  },
  sprinter: {
    art: coral,
    page: navy,
    eye: 'open',
    back: [
      line('M880 240h260M960 420h220M1000 640h160M850 850h240', cream, 34),
      line('M40 800h170M10 900h260', cream, 26),
    ],
    front: [
      line('M535 225C545 340 600 430 690 480', blue, 70, { clip: HEAD }),
      fill(circle(672, 466, 34), blue),
      line('M680 465q130-50 260 0M680 475q110 30 190 130', blue, 34),
      line('M365 410L455 440', navy, 18),
    ],
  },
  loyal: {
    art: ice,
    page: coral,
    eye: 'none',
    back: [
      fill(
        'M200 300C140 220 30 260 60 360C80 420 150 460 200 500C250 460 320 420 340 360C370 260 260 220 200 300Z',
        coral,
      ),
    ],
    front: [
      fill(
        'M408 440C390 410 345 420 352 458C358 485 390 500 408 515C426 500 458 485 464 458C471 420 426 410 408 440Z',
        coral,
      ),
      fill(circle(300, 575, 34), coral, { alpha: 0.45 }),
    ],
  },
  explorer: {
    art: blue,
    page: navy,
    eye: 'none',
    back: [
      fill(
        'M30 860L150 800L290 850L250 930L80 940ZM780 120L900 80L1000 140L930 200L800 190Z',
        cream,
        { alpha: 0.6 },
      ),
    ],
    front: [
      line('M80 330L400 455', navy, 104),
      line('M80 330L190 372', sun, 130),
      fill(circle(400, 458, 62), navy),
      fill(circle(400, 458, 30), ice),
      fill('M470 260C540 130 700 140 735 265Z', sun),
      fill(box(440, 250, 330, 44, 22), coral),
    ],
  },
  endurance: {
    art: navy,
    page: deep,
    eye: 'open',
    back: [fill('M240 40L90 380h110L120 640L420 250H285L370 40Z', sun)],
    front: [
      fill(box(100, 660, 240, 300, 34), sun),
      line('M160 760h120M220 700v120M167 718l106 84M273 718l-106 84', navy, 18),
      fill(box(130, 860, 180, 34, 17), navy),
      fill(circle(350, 800, 70), cream),
    ],
  },
  hibernator: {
    art: navy,
    page: blue,
    eye: 'closed',
    back: [
      fill('M140 120a105 105 0 1 0 105 155a88 88 0 1 1-105-155Z', sun),
      fill(spark(360, 120, 34) + spark(120, 430, 22) + spark(960, 90, 28), cream),
    ],
    front: [
      fill(
        'M420 300C500 130 700 70 900 130C820 150 790 210 760 290C650 250 520 260 420 300Z',
        coral,
      ),
      fill(circle(915, 135, 52), cream),
      line('M425 298C540 245 660 245 765 290', cream, 52),
      line('M70 640h70l-70 80h70M190 560h48l-48 56h48', ice, 18),
    ],
  },
  wanderer: {
    art: blue,
    page: navy,
    eye: 'open',
    back: [fill(spark(150, 160, 40) + spark(300, 330, 24) + spark(960, 110, 32), cream)],
    front: [
      fill(
        circle(90, 900, 34) + circle(130, 840, 15) + circle(175, 865, 15) + circle(60, 840, 15),
        ice,
      ),
      fill(
        circle(270, 990, 34) + circle(310, 930, 15) + circle(355, 955, 15) + circle(240, 930, 15),
        ice,
      ),
    ],
  },
}

export { SLEEPING_EYE }
