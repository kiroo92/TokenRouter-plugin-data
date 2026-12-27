// shareCard.ts renders the downloadable year card on a local canvas: the titled
// bear, four usage figures and the reader's invite link with its QR code. It
// carries no account identifier beyond that link and no billing amount.

import QRCode from 'qrcode'
import { CHIN, COLOR, HEAD, NOSE } from '@/components/annual/bear'
import { SLEEPING_EYE, TITLE_ART, type Shape } from './titleArt'
import type { TitleId } from './titles'

export interface ShareCardContent {
  title: TitleId
  siteName: string
  logo: string // Sanitized site logo URL.
  eyebrow: string
  name: string
  line: string
  stats: { value: string; label: string }[]
  footnote: string
  slogan: string
  tagline: string
  link: string
}

const WIDTH = 1080
const HEIGHT = 2080
const FONT = '"Plus Jakarta Sans Variable","Noto Sans SC Variable",sans-serif'

function paint(context: CanvasRenderingContext2D, shape: Shape) {
  const path = new Path2D(shape.d)
  context.save()
  context.globalAlpha = shape.alpha ?? 1
  if (shape.clip) context.clip(new Path2D(shape.clip))
  if (shape.fill) {
    context.fillStyle = shape.fill
    context.fill(path)
  } else {
    context.strokeStyle = shape.stroke ?? COLOR.navy
    context.lineWidth = shape.width ?? 1
    context.lineCap = shape.dash ? 'butt' : 'round'
    context.lineJoin = 'round'
    if (shape.dash) context.setLineDash(shape.dash)
    context.stroke(path)
  }
  context.restore()
}

// A remote logo without CORS headers would taint the canvas and block export, so
// request it anonymously and fall back to no image when the server refuses.
async function loadImage(source: string): Promise<HTMLImageElement | null> {
  const image = new Image()
  image.crossOrigin = 'anonymous'
  image.src = source
  try {
    await image.decode()
    return image
  } catch {
    return null
  }
}

// Canvas text does not wrap by itself; break on characters so both CJK and long
// Latin lines stay inside the card.
function wrap(context: CanvasRenderingContext2D, text: string, width: number): string[] {
  const words = /\p{Script=Han}/u.test(text) ? Array.from(text) : text.split(/(?<=\s)/)
  const lines = ['']
  for (const word of words) {
    const next = lines[lines.length - 1] + word
    if (lines[lines.length - 1] && context.measureText(next).width > width) lines.push(word)
    else lines[lines.length - 1] = next
  }
  return lines.slice(0, 2)
}

export async function renderShareCard(content: ShareCardContent): Promise<string> {
  const canvas = document.createElement('canvas')
  canvas.width = WIDTH
  canvas.height = HEIGHT
  const context = canvas.getContext('2d')
  if (!context) return ''
  const sample = [
    content.name,
    content.line,
    content.slogan,
    content.tagline,
    content.eyebrow,
  ].join('')
  await Promise.all(
    [500, 700, 900].map((weight) =>
      document.fonts?.load(`${weight} 40px "Noto Sans SC Variable"`, sample),
    ),
  ).catch(() => undefined)

  const text = (
    value: string,
    x: number,
    y: number,
    size: number,
    color: string,
    weight = 500,
    max = WIDTH - x - 72,
    align: CanvasTextAlign = 'left',
  ) => {
    context.font = `${weight} ${size}px ${FONT}`
    context.fillStyle = color
    context.textAlign = align
    context.fillText(value, x, y, max)
  }
  const block = (x: number, y: number, w: number, h: number, color: string) => {
    context.fillStyle = color
    context.fillRect(x, y, w, h)
  }

  const art = TITLE_ART[content.title]
  block(0, 0, WIDTH, 1070, art.art)
  context.save()
  context.beginPath()
  context.rect(0, 0, WIDTH, 1070)
  context.clip()
  context.translate(230, 50)
  context.scale(0.83, 0.83)
  art.back.forEach((shape) => paint(context, shape))
  for (const [d, color] of [
    [HEAD, COLOR.cream],
    [CHIN, COLOR.ice],
    [NOSE, COLOR.navy],
  ])
    paint(context, { d, fill: color })
  if (art.eye === 'open') {
    context.fillStyle = COLOR.navy
    context.beginPath()
    context.ellipse(408, 460, 36, 29, 0, 0, Math.PI * 2)
    context.fill()
  }
  if (art.eye === 'closed') paint(context, { d: SLEEPING_EYE, stroke: COLOR.navy, width: 15 })
  art.front.forEach((shape) => paint(context, shape))
  context.restore()

  const onArt = art.art === COLOR.ice || art.art === COLOR.sun ? COLOR.navy : COLOR.cream
  text(content.eyebrow, 72, 916, 38, onArt, 700)
  text(content.name, 68, 1022, 100, onArt, 900)

  block(0, 1070, WIDTH, 670, COLOR.cream)
  context.font = `600 36px ${FONT}`
  const lines = wrap(context, content.line, WIDTH - 144)
  lines.forEach((value, i) => text(value, 72, 1146 + i * 50, 36, COLOR.navy, 600))
  content.stats.forEach((stat, i) => {
    const x = 72 + (i % 2) * 500
    const y = 1300 + Math.floor(i / 2) * 150
    text(stat.value, x, y, 64, COLOR.navy, 800, 440)
    text(stat.label, x, y + 46, 30, COLOR.muted, 500, 440)
  })
  const logo = await loadImage(content.logo)
  if (logo) context.drawImage(logo, 72, 1600, 88, 88)
  text(content.siteName, logo ? 180 : 72, 1660, 48, COLOR.navy, 800, 480)
  text(content.footnote, 1008, 1656, 30, COLOR.muted, 500, 320, 'right')

  block(0, 1740, WIDTH, HEIGHT - 1740, COLOR.navy)
  text(content.slogan, 72, 1852, 58, COLOR.sun, 900, 620)
  text(content.tagline, 72, 1924, 34, COLOR.cream, 700, 620)
  text(content.link.replace(/^https?:\/\//, ''), 72, 2014, 28, COLOR.cream, 500, 620)
  const code = await QRCode.toDataURL(content.link, {
    width: 272,
    margin: 2,
    color: { dark: COLOR.navy, light: '#FFFFFF' },
  })
  const qr = await loadImage(code)
  if (qr) context.drawImage(qr, 736, 1774, 272, 272)

  return canvas.toDataURL('image/png')
}
