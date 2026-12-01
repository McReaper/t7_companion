import type { ThemeSetArgs, ThemeStyle } from 'claude-code'

import { makeColors } from './make-colors.js'

// The look of Black Ops III's menus: dark gunmetal, an orange that marks what
// is selected, corners cut at 45°, a tactical grid and embers. Light mode is the
// same kit by day: grey concrete, a burnt orange.

/** The orange of the menus, as the colors' accent seeds it. */
export const ORANGE = '#f7861c'
/**
 * The orange the terminal paints the build bar with: whether the person's
 * terminal is dark or light can't be read, and this one reads on both, 6.5:1
 * on black and 3:1 on white.
 */
export const TERMINAL_ORANGE = '#e37800'

export const SCENE_NAME = 'bo3'

const { theme, problems } = makeColors({
  label: 'Black Ops III',
  // danger stays a red, success a green and warning a yellow, set apart from
  // the orange; pro, which colors code literals, the purple of the Aether
  roles: { accent: ORANGE, danger: '#d9433a', success: '#7fae3c', warning: '#e8c21a', pro: '#9b6bd6' },
  light: {
    gray: {
      anchors: {
        'surface-0': '#e7e4df',
        'surface-1': '#efede9',
        'surface-2': '#f7f6f3',
        'text-primary': '#15171a',
        'text-secondary': '#363a3f',
        'text-muted': '#545960',
      },
    },
  },
  dark: {
    // the menus' bright orange fills the buttons by night; by day, white words
    // on it would fade, so the light mode keeps the darker fill
    roles: { accent: { seed: ORANGE, fillShade: 300 } },
    gray: {
      anchors: {
        'surface-0': '#0e1013',
        'surface-1': '#14171b',
        'surface-2': '#1a1e23',
        'surface-3': '#20252b',
        'text-primary': '#ebe8e3',
        'text-secondary': '#c3bfb8',
        'text-muted': '#9b978f',
      },
    },
  },
})

/** A line that would stop the desktop app painting the colors, if any. */
export const UNPAINTED = problems.find(line => line.startsWith("Desktop won't paint")) ?? null

// The emblem in the top right corner, our own: a III of three slanted bars in
// a frame with cut corners. Lights run round each outline, as karts round a
// track: two on the frame, one on each bar.
const EMBLEM_X = 1335
const EMBLEM_Y = 150
const FRAME = 'M28 0H192L220 28V192L192 220H28L0 192V28Z'
const BARS = [
  'M35 172L65 48H95L65 172Z',
  'M80 172L110 48H140L110 172Z',
  'M125 172L155 48H185L155 172Z',
] // in the frame's own units

function emblem(): string {
  const lights = [
    `<path class="track" d="${FRAME}" pathLength="1000"/>`,
    `<path class="kart" d="${FRAME}" pathLength="1000" style="animation-duration:9s"/>`,
    `<path class="kart" d="${FRAME}" pathLength="1000" style="animation-duration:9s;animation-delay:-4.5s"/>`,
    ...BARS.flatMap((d, i) => [
      `<path class="bar" d="${d}"/>`,
      `<path class="track" d="${d}" pathLength="1000"/>`,
      `<path class="kart" d="${d}" pathLength="1000" style="animation-duration:${6 + i}s;animation-delay:${-i * 2}s"/>`,
    ]),
  ]
  return `<g transform="translate(${EMBLEM_X} ${EMBLEM_Y}) scale(.9)" filter="url(#halo)">${lights.join('')}</g>`
}

// Embers rise along both edges, away from the words in the middle: x, y, size,
// seconds a rise takes, and when it starts.
const EMBERS: readonly (readonly [number, number, number, number, number])[] = [
  [90, 960, 2.2, 34, 0],
  [170, 900, 1.6, 41, -12],
  [240, 990, 2.6, 29, -20],
  [60, 820, 1.4, 46, -31],
  [300, 940, 1.8, 38, -7],
  [130, 1000, 1.2, 52, -26],
  [1310, 980, 2.4, 33, -4],
  [1390, 910, 1.5, 44, -18],
  [1470, 990, 2.0, 36, -27],
  [1540, 860, 1.3, 49, -9],
  [1250, 1000, 1.7, 40, -35],
  [1440, 1010, 2.8, 31, -15],
  [200, 1020, 3.2, 27, -3],
  [40, 990, 2.4, 35, -22],
  [350, 1000, 1.6, 43, -38],
  [1360, 1020, 3.0, 28, -11],
  [1520, 1000, 2.2, 37, -24],
  [1280, 960, 1.4, 47, -40],
]

function embers(): string {
  return EMBERS.map(
    ([x, y, r, s, d], i) =>
      `<circle class="ember" cx="${x}" cy="${y}" r="${(r * 1.4).toFixed(1)}" style="animation-duration:${s}s;animation-delay:${d}s;--drift:${i % 2 === 0 ? 24 : -18}px"/>`,
  ).join('')
}

/**
 * The scene behind the conversation: a dark ground with a faint glow, a
 * tactical grid, an emblem in the top right corner with lights running
 * round it, embers rising
 * along the edges and a slow scan band. Still, for a person who asked for
 * reduced motion, it keeps everything but the band, which rests off screen.
 */
export const SCENE = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1600 1000" preserveAspectRatio="xMidYMid slice">
<style>
.ground{fill:#0e1013}
.edge{stop-color:#050607}
.glow{stop-color:${ORANGE}}
.grid{fill:none;stroke:#9aa3ad;stroke-opacity:.08}
.major{fill:none;stroke:#9aa3ad;stroke-opacity:.16}
.track{fill:none;stroke:${ORANGE};stroke-opacity:.3;stroke-width:1.5}
.bar{fill:${ORANGE};fill-opacity:.07}
.kart{fill:none;stroke:#ffb15c;stroke-width:3;stroke-linecap:round;stroke-dasharray:70 930;animation:lap linear infinite}
.ember{fill:#ffa04a;opacity:.7;animation:rise linear infinite}
.scan{animation:scan 18s linear infinite}
.band{stop-color:${ORANGE}}
@keyframes rise{0%{transform:translate(0,0);opacity:0}12%{opacity:1}80%{opacity:.6}100%{transform:translate(var(--drift),-640px);opacity:0}}
@keyframes scan{0%{transform:translateY(0)}100%{transform:translateY(1480px)}}
@keyframes lap{0%{stroke-dashoffset:1000}100%{stroke-dashoffset:0}}
@media (prefers-color-scheme: light){
.ground{fill:#e7e4df}
.edge{stop-color:#cfccc6}
.glow{stop-color:#e37800}
.grid{stroke:#2a2f35;stroke-opacity:.09}
.major{stroke:#2a2f35;stroke-opacity:.16}
.track{stroke:#b96500;stroke-opacity:.4}
.bar{fill:#b96500;fill-opacity:.08}
.kart{stroke:#e37800}
.ember{fill:#c86400}
.band{stop-color:#b96500}
}
</style>
<defs>
<radialGradient id="vignette" cx="50%" cy="45%" r="75%"><stop offset="55%" class="edge" stop-opacity="0"/><stop offset="100%" class="edge" stop-opacity=".9"/></radialGradient>
<radialGradient id="glow" cx="0%" cy="100%" r="60%"><stop offset="0%" class="glow" stop-opacity=".24"/><stop offset="100%" class="glow" stop-opacity="0"/></radialGradient>
<radialGradient id="glow2" cx="91%" cy="25%" r="30%"><stop offset="0%" class="glow" stop-opacity=".12"/><stop offset="100%" class="glow" stop-opacity="0"/></radialGradient>
<linearGradient id="band" x1="0" y1="0" x2="0" y2="1"><stop offset="0%" class="band" stop-opacity="0"/><stop offset="50%" class="band" stop-opacity=".1"/><stop offset="100%" class="band" stop-opacity="0"/></linearGradient>
<filter id="halo" x="-20%" y="-20%" width="140%" height="140%"><feGaussianBlur in="SourceGraphic" stdDeviation="3" result="blur"/><feMerge><feMergeNode in="blur"/><feMergeNode in="SourceGraphic"/></feMerge></filter>
<pattern id="fine" width="40" height="40" patternUnits="userSpaceOnUse"><path class="grid" d="M40 0H0V40"/></pattern>
<pattern id="coarse" width="200" height="200" patternUnits="userSpaceOnUse"><path class="major" d="M200 0H0V200"/></pattern>
</defs>
<rect class="ground" width="1600" height="1000"/>
<rect width="1600" height="1000" fill="url(#fine)"/>
<rect width="1600" height="1000" fill="url(#coarse)"/>
<rect width="1600" height="1000" fill="url(#glow)"/>
<rect width="1600" height="1000" fill="url(#glow2)"/>
${emblem()}
${embers()}
<rect class="scan" y="-240" width="1600" height="240" fill="url(#band)"/>
<rect width="1600" height="1000" fill="url(#vignette)"/>
</svg>`

// A cut corner at the top left and the bottom right, as the menus' panels.
const CHAMFER = 'M10 0H64V54L54 64H0V10Z'

/** How the conversation's rows look in the desktop app. */
export const STYLE: ThemeStyle = {
  // headings in the orange, spaced like the menus' titles
  Heading: { color: 'text-accent', fontWeight: 'semibold', letterSpacing: 1 },
  // the person's message: a panel with cut corners, an orange edge down its
  // left side and along the cut, as a selected menu row
  UserMessage: {
    backgroundColor: 'surface-3',
    paddingY: 12,
    paddingLeft: 18,
    paddingRight: 14,
    fill: {
      vector: {
        viewBox: 64,
        slice: 16,
        paths: [
          { d: CHAMFER, color: 'surface-3' },
          { d: 'M0 10L10 0H13.5L3 10.5V64H0Z', color: 'fill-accent' },
        ],
      },
    },
  },
  // the reply: a card framed by two orange HUD brackets
  AssistantMessage: {
    backgroundColor: 'surface-1',
    padding: 14,
    fill: {
      vector: {
        viewBox: 64,
        slice: 16,
        paths: [
          { d: 'M0 0H64V64H0Z', color: 'surface-1' },
          { d: 'M1 14V1H14', strokeWidth: 2, color: 'fill-accent' },
          { d: 'M63 50V63H50', strokeWidth: 2, color: 'fill-accent' },
        ],
      },
    },
  },
  // tool calls in code type on a square strip, as the menus' readouts
  ToolUse: {
    color: 'text-secondary',
    fontFamily: ['code'],
    backgroundColor: 'surface-1',
    borderColor: 'border',
    radius: 0,
    paddingX: 8,
  },
}

/** The look without the conversation's style: for a build that refuses `style`. */
export const PLAIN_LOOK: ThemeSetArgs = {
  colors: theme,
  backdrop: { scene: SCENE_NAME, glass: { blur: 14, opacity: 0.72 } },
}

/** The whole look. */
export const LOOK: ThemeSetArgs = { ...PLAIN_LOOK, style: STYLE }
