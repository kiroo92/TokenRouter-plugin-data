// bear.ts holds the bear mark redrawn as vectors on a 1024 grid, plus the flat
// palette taken from it. The scenes and the share card draw from these paths so
// the character stays identical everywhere.

export const COLOR = {
  blue: '#1464DA',
  cream: '#FFF9EC',
  navy: '#0C1E37',
  ice: '#A1D5FF',
  sun: '#FFB547',
  pale: '#DCEEFF',
  deep: '#0F4FB0',
  mid: '#4B93EE',
  soft: '#7FC0F8',
  coral: '#FF6F61',
  glow: '#FFD37A',
  muted: '#425777',
} as const

export const HEAD =
  'M128 520C122 450 150 418 225 411C290 404 325 386 370 345C440 282 540 236 647 250C668 208 708 182 756 182C815 183 862 228 862 283C862 309 852 330 836 348C905 389 965 436 1024 490C1060 620 990 820 798 937C720 884 640 874 560 870C470 865 390 850 332 825C200 764 130 668 128 520Z'
export const CHIN =
  'M332 825C390 850 470 865 560 870C640 874 720 884 798 937C730 982 655 1010 573 1020C540 915 450 878 332 825Z'
export const NOSE =
  'M133 459C158 439 222 440 234 464C250 496 204 542 169 553C134 561 121 510 122 486C123 470 126 464 133 459Z'
export const SLEEPING_EYE = 'M372 456q36 30 72 0'
// Extends the head into a body wherever the bear runs off the edge of a scene.
export const BODY =
  'M798 937C900 870 990 760 1024 490L1420 760V1600H560L573 1020C655 1010 730 982 798 937Z'
