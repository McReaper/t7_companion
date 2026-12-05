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

// A few embers rise along both sides, away from the conversation's column:
// where across the window (a share of it), their size, seconds a rise takes,
// and when it starts.
const EMBERS: readonly (readonly [number, number, number, number])[] = [
  [4, 1.8, 44, 0],
  [9, 1.3, 52, -19],
  [14, 2.2, 39, -33],
  [6, 1.5, 48, -41],
  [86, 1.6, 46, -8],
  [91, 2.0, 41, -27],
  [95, 1.3, 54, -14],
  [89, 1.8, 50, -38],
]

function embers(): string {
  return EMBERS.map(
    ([x, r, s, d], i) =>
      `<circle class="ember" cx="${x}%" cy="100%" r="${(r * 1.4).toFixed(1)}" style="animation-duration:${s}s;animation-delay:${d}s;--drift:${i % 2 === 0 ? 24 : -18}px"/>`,
  ).join('')
}

/**
 * The scene behind the conversation, kept quiet: a dark ground with a faint
 * orange glow in its lower corners, a tactical grid, and a few embers rising
 * along the sides.
 */
function scene(): string {
  return `<svg xmlns="http://www.w3.org/2000/svg" width="100%" height="100%">
<style>
.ground{fill:url(#ground)}
.g0{stop-color:#181b20}
.g1{stop-color:#0b0d10}
.edge{stop-color:#050607}
.glow{stop-color:${ORANGE}}
.grid{fill:none;stroke:#9aa3ad;stroke-opacity:.05}
.major{fill:none;stroke:#9aa3ad;stroke-opacity:.09}
.ember{fill:#ffa04a;opacity:.45;animation:rise linear infinite}
@keyframes rise{0%{transform:translate(0,0);opacity:0}12%{opacity:1}80%{opacity:.6}100%{transform:translate(var(--drift),-700px);opacity:0}}
@media (prefers-color-scheme: light){
.g0{stop-color:#efece7}
.g1{stop-color:#dcd8d1}
.edge{stop-color:#cfccc6}
.glow{stop-color:#e37800}
.grid{stroke:#2a2f35;stroke-opacity:.07}
.major{stroke:#2a2f35;stroke-opacity:.12}
.ember{fill:#c86400}
}
</style>
<defs>
<radialGradient id="ground" cx="55%" cy="40%" r="80%"><stop offset="0%" class="g0"/><stop offset="100%" class="g1"/></radialGradient>
<radialGradient id="vignette" cx="50%" cy="45%" r="75%"><stop offset="45%" class="edge" stop-opacity="0"/><stop offset="100%" class="edge" stop-opacity=".55"/></radialGradient>
<radialGradient id="glow" cx="0%" cy="100%" r="60%"><stop offset="0%" class="glow" stop-opacity=".12"/><stop offset="100%" class="glow" stop-opacity="0"/></radialGradient>
<radialGradient id="glow2" cx="100%" cy="100%" r="60%"><stop offset="0%" class="glow" stop-opacity=".08"/><stop offset="45%" class="glow" stop-opacity=".03"/><stop offset="100%" class="glow" stop-opacity="0"/></radialGradient>
<pattern id="fine" width="40" height="40" patternUnits="userSpaceOnUse"><path class="grid" d="M40 0H0V40"/></pattern>
<pattern id="coarse" width="200" height="200" patternUnits="userSpaceOnUse"><path class="major" d="M200 0H0V200"/></pattern>
</defs>
<rect class="ground" width="100%" height="100%"/>
<rect width="100%" height="100%" fill="url(#fine)"/>
<rect width="100%" height="100%" fill="url(#coarse)"/>
<rect width="100%" height="100%" fill="url(#glow)"/>
<rect width="100%" height="100%" fill="url(#glow2)"/>
${embers()}
<rect width="100%" height="100%" fill="url(#vignette)"/>
</svg>`
}

export const SCENE = scene()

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
