import type { ThemeSetArgs, ThemeStyle } from 'claude-code'

import { makeColors } from './make-colors.js'

// The look of Black Ops III's menus: dark gunmetal, an orange that marks what
// is selected, corners cut at 45Â°, a tactical grid and embers. Light mode is the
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

// T7 Companion's logo, as docs/media/logo.svg draws it in a 256-unit square:
// three panels, the outer two notched like the menus' frames, and a circuit
// traced across them, along which pulses of light run. The scene draws it
// large: the outer panels stand at the window's two sides, and the middle one
// stands behind the conversation's column. Lights run round each
// outline, as karts round a track.
const PANELS = [
  'M38 30L98 30L98 226L38 226L38 196L48 184L48 72L38 60Z',
  'M106 30L150 30L150 226L106 226Z',
  'M158 30L218 30L218 60L208 72L208 184L218 196L218 226L158 226Z',
]
const TRACES =
  'M96 272L24 272L-24 224M240 168L216 144L192 144L96 48L72 48L8 -16M-16 112L40 56L40 40M112 120L144 120M184 48L216 48L264 0L264 -24M72 184L88 200L128 200L200 272M104 240L120 256L120 280M152 152L128 152L104 176L88 176L24 112M168 24L136 -8L112 -8L104 -16M24 24L0 24L-16 40L-16 64L-8 72M72 136L32 96M16 152L0 152L-24 128M240 120L200 120M232 72L280 24M144 40L184 80L200 80L224 104M8 216L24 200L64 200M272 128L272 160L280 168M96 80L64 80L56 88M160 256L144 240L128 240M24 168L56 168M264 232L248 232L224 256L208 256M224 216L264 176M144 -24L176 -24L208 8L192 24L184 24M104 24L56 -24M160 208L176 208L208 240M64 256L40 256L16 232M88 224L112 224L120 216M280 56L240 96M232 280L264 248M72 104L112 104M8 280L-24 280M64 8L32 -24M168 176L184 192L224 192L232 184M280 80L280 112M8 184L-16 208L-24 208M208 32L232 8L232 -16L224 -24M-24 -8L-24 24M152 80L184 112M216 168L192 168L176 152L168 152M144 136L120 136L104 152L88 152M96 256L56 216M152 184L120 184M248 216L280 184M-24 168L8 168M256 144L256 104M112 8L128 24L128 56'
const NODES: readonly (readonly [number, number])[] = [[-24, -8], [-24, 24], [-24, 128], [-24, 168], [-24, 208], [-24, 224], [-24, 280], [-16, 112], [-8, 72], [8, -16], [8, 168], [8, 184], [8, 216], [8, 280], [16, 152], [16, 232], [24, 24], [24, 112], [24, 168], [32, -24], [32, 96], [40, 40], [56, -24], [56, 88], [56, 168], [56, 216], [64, 8], [64, 200], [64, 256], [72, 104], [72, 136], [72, 184], [88, 152], [88, 224], [96, 80], [96, 256], [96, 272], [104, -16], [104, 24], [104, 240], [112, 8], [112, 104], [112, 120], [120, 184], [120, 216], [120, 280], [128, 56], [128, 240], [144, -24], [144, 40], [144, 120], [144, 136], [152, 80], [152, 152], [152, 184], [160, 208], [160, 256], [168, 24], [168, 152], [168, 176], [184, 24], [184, 48], [184, 112], [200, 120], [200, 272], [208, 32], [208, 240], [208, 256], [216, 168], [224, -24], [224, 104], [224, 216], [232, 72], [232, 184], [232, 280], [240, 96], [240, 120], [240, 168], [248, 216], [256, 104], [256, 144], [264, -24], [264, 176], [264, 232], [264, 248], [272, 128], [280, 24], [280, 56], [280, 80], [280, 112], [280, 168], [280, 184]]

// Pulses of light run along the circuit's longest traces, one after another:
// each crosses its trace in a third of its period, then waits for the next.
const PULSES = 12

// A light that moves is a comet: a bright head, and behind it a tail that
// fades out, drawn as dashes of one path whose heads meet, each longer and
// fainter than the last. `cycle`: a dash and its gap, in the path's length.
const COMETS = {
  pulse: { cycle: 300, tail: [4, 9, 16, 26] },
  kart: { cycle: 1000, tail: [14, 36, 70, 120] },
} as const
const FADE = [1, 0.5, 0.24, 0.1]

function comet(kind: keyof typeof COMETS, d: string, pathLength: number, timing: string): string {
  return COMETS[kind].tail
    .map((_, i) => `<path class="${kind} ${kind}${i}" d="${d}" pathLength="${pathLength}" style="${timing}"/>`)
    .join('')
}

// Each dash's head starts at the path's start and ends one cycle on; the head
// sits at its length less the offset.
function cometRules(): string {
  return Object.entries(COMETS)
    .flatMap(([kind, { cycle, tail }]) =>
      tail.map(
        (length, i) =>
          `.${kind}${i}{stroke-dasharray:${length} ${cycle - length};stroke-dashoffset:${length};stroke-opacity:${FADE[i]};animation-name:${kind}${i}}` +
          `@keyframes ${kind}${i}{0%{stroke-dashoffset:${length}}100%{stroke-dashoffset:${length - cycle}}}`,
      ),
    )
    .join('')
}

function pulses(): string {
  const traces = TRACES.split('M')
    .filter(d => d !== '')
    .map(d => `M${d}`)
    .sort((a, b) => b.length - a.length)
    .slice(0, PULSES)
  return traces
    .map(
      (d, i) =>
        comet('pulse', d, 100, `animation-duration:${4 + (i % 4)}s;animation-delay:${-((i * 1.7) % 6).toFixed(1)}s`),
    )
    .join('')
}

// The desktop app's layout, as measured in its Code tab: the scene spans the
// whole window, the sidebar its first 270 points, and the conversation's
// column (680 points, the message box 736) is centred in what is left. So
// the column's centre is the scene's plus half the sidebar.
const SIDEBAR_HALF = 135
// The middle panel's edges stand just outside the column's frosted panel,
// which blurs what lies under it: a little wider than the message box.
const COLUMN_HALF = 415
// Each outer panel stands that far out from its rail, that wide.
const PANEL_GAP = 70
const PANEL_WIDTH = 300

/** One outer panel of the logo, large, beside a rail. */
function side(panel: 0 | 2): string {
  const d = PANELS[panel] ?? ''
  const box = panel === 0 ? '38 30 60 196' : '158 30 60 196'
  const clip = panel === 0 ? 'left' : 'right'
  const shift = panel === 0 ? SIDEBAR_HALF - COLUMN_HALF - PANEL_GAP - PANEL_WIDTH : SIDEBAR_HALF + COLUMN_HALF + PANEL_GAP
  const nodes = NODES.map(([cx, cy]) => `<circle class="node" cx="${cx}" cy="${cy}" r=".9"/>`).join('')
  return (
    `<g transform="translate(${shift} 0)"><svg x="50%" y="6%" width="${PANEL_WIDTH}" height="88%" viewBox="${box}" preserveAspectRatio="${panel === 0 ? 'xMaxYMid' : 'xMinYMid'} meet" overflow="visible">` +
    `<path class="bed" d="${d}" filter="url(#soft)"/><path class="bar" d="${d}"/>` +
    `<g clip-path="url(#${clip})"><path class="trace" d="${TRACES}"/>${nodes}<g filter="url(#halo)">${pulses()}</g></g>` +
    `<g filter="url(#halo)"><path class="track" d="${d}" pathLength="1000"/>${comet('kart', d, 1000, `animation-duration:${panel === 0 ? 11 : 13}s;animation-delay:${panel === 0 ? 0 : -5}s`)}</g>` +
    '</svg></g>'
  )
}

/**
 * The middle panel, behind the column, filled and outlined as the outer ones
 * are, a light running round it. Its box is 166 by 196 of the logo's units
 * (830 points wide at the outer panels' 5 points a unit), scaled as theirs by
 * the window's height: the three share their top and bottom, as in the logo.
 */
function middle(): string {
  const width = 2 * COLUMN_HALF
  const units = width / (PANEL_WIDTH / 60)
  const d = `M0 30H${units}V226H0Z`
  // motes drifting up inside it: where across (a share of its width), how
  // big, seconds a rise takes, when it starts
  const motes = [
    [0.06, 0.5, 23, 0], [0.14, 0.35, 31, -9], [0.22, 0.45, 27, -17], [0.31, 0.3, 35, -4],
    [0.4, 0.4, 29, -21], [0.5, 0.55, 25, -12], [0.59, 0.3, 33, -26], [0.68, 0.45, 28, -6],
    [0.77, 0.35, 30, -15], [0.86, 0.5, 26, -23], [0.94, 0.4, 32, -2],
  ]
    .map(
      ([x = 0, r = 0, s = 0, delay = 0], i) =>
        `<circle class="mote" cx="${(x * units).toFixed(1)}" cy="226" r="${(r * 1.8).toFixed(2)}" style="animation-duration:${s}s;animation-delay:${delay}s;--sway:${i % 2 === 0 ? 3 : -3}px"/>`,
    )
    .join('')
  return (
    `<g transform="translate(${SIDEBAR_HALF - COLUMN_HALF} 0)">` +
    `<svg x="50%" y="6%" width="${width}" height="88%" viewBox="0 30 ${units} 196" preserveAspectRatio="xMidYMid meet" overflow="visible">` +
    `<path class="bar" d="${d}"/>` +
    `<clipPath id="middleClip"><path d="${d}"/></clipPath>` +
    // the logo's circuit runs on under the column: its field, shifted so its
    // middle (128) falls in this panel's
    `<g clip-path="url(#middleClip)"><g transform="translate(${(units / 2 - 128).toFixed(1)} 0)">` +
    `<path class="trace mid" d="${TRACES}"/>${NODES.map(([cx, cy]) => `<circle class="node" cx="${cx}" cy="${cy}" r=".9"/>`).join('')}` +
    `<g filter="url(#halo)">${pulses()}</g></g>` +
    `<g filter="url(#halo)">${motes}</g></g>` +
    `<g filter="url(#halo)"><path class="track" d="${d}" pathLength="1000"/>${comet('kart', d, 1000, 'animation-duration:17s;animation-delay:-3s')}</g>` +
    '</svg></g>'
  )
}

// Embers rise along both sides, away from the column: where across the
// window (a share of it), their size, seconds a rise takes, and when it starts.
const EMBERS: readonly (readonly [number, number, number, number])[] = [
  [3, 2.2, 34, 0],
  [7, 1.6, 41, -12],
  [11, 2.6, 29, -20],
  [4, 1.4, 46, -31],
  [15, 1.8, 38, -7],
  [9, 1.2, 52, -26],
  [13, 3.2, 27, -3],
  [2, 2.4, 35, -22],
  [18, 1.6, 43, -38],
  [82, 2.4, 33, -4],
  [87, 1.5, 44, -18],
  [92, 2.0, 36, -27],
  [96, 1.3, 49, -9],
  [85, 1.7, 40, -35],
  [90, 2.8, 31, -15],
  [94, 3.0, 28, -11],
  [98, 2.2, 37, -24],
  [80, 1.4, 47, -40],
]

function embers(): string {
  return EMBERS.map(
    ([x, r, s, d], i) =>
      `<circle class="ember" cx="${x}%" cy="100%" r="${(r * 1.4).toFixed(1)}" style="animation-duration:${s}s;animation-delay:${d}s;--drift:${i % 2 === 0 ? 24 : -18}px"/>`,
  ).join('')
}

/**
 * The scene behind the conversation: a dark ground with a faint glow, a
 * tactical grid, T7 Companion's logo drawn large (its outer panels at the
 * window's sides, its middle one behind the column), embers rising
 * along the sides and a slow scan band. It is drawn in points, with no
 * viewBox, so the panels keep to the column whatever the window's size. Still, for a person who asked for
 * reduced motion, it keeps everything but the band, which rests off screen.
 */
function scene(): string {
  return `<svg xmlns="http://www.w3.org/2000/svg" width="100%" height="100%">
<style>
.ground{fill:url(#ground)}
.g0{stop-color:#181b20}
.g1{stop-color:#0b0d10}
.edge{stop-color:#050607}
.glow{stop-color:${ORANGE}}
.grid{fill:none;stroke:#9aa3ad;stroke-opacity:.06}
.major{fill:none;stroke:#9aa3ad;stroke-opacity:.12}
.track{fill:none;stroke:url(#edge);stroke-width:2.5;stroke-linejoin:miter;vector-effect:non-scaling-stroke}
.e0{stop-color:${ORANGE};stop-opacity:.8}
.e1{stop-color:#a84a00;stop-opacity:.3}
.trace{fill:none;stroke:${ORANGE};stroke-opacity:.22;stroke-width:1.3;stroke-linejoin:round;vector-effect:non-scaling-stroke}
.mid{stroke-opacity:.34}
.pulse{fill:none;stroke:#ffc27a;stroke-width:.6;stroke-linecap:round;animation-timing-function:linear;animation-iteration-count:infinite}
.node{fill:#0e1013;stroke:${ORANGE};stroke-opacity:.6;stroke-width:1.2;vector-effect:non-scaling-stroke}
.bar{fill:url(#fill)}
.f0{stop-color:${ORANGE};stop-opacity:.07}
.f1{stop-color:${ORANGE};stop-opacity:.01}
.bed{fill:${ORANGE};opacity:.07}
.kart{fill:none;stroke:#ffb15c;stroke-width:.55;stroke-linecap:round;animation-timing-function:linear;animation-iteration-count:infinite}
${cometRules()}
.ember{fill:#ffa04a;opacity:.7;animation:rise linear infinite}
.mote{fill:#ffb15c;opacity:.8;animation:drift linear infinite}
.scan{animation:scan 18s linear infinite}
.band{stop-color:${ORANGE}}
@keyframes rise{0%{transform:translate(0,0);opacity:0}12%{opacity:1}80%{opacity:.6}100%{transform:translate(var(--drift),-700px);opacity:0}}
@keyframes drift{0%{transform:translate(0,0);opacity:0}15%{opacity:1}50%{transform:translate(var(--sway),-98px)}85%{opacity:.5}100%{transform:translate(0,-196px);opacity:0}}
@keyframes scan{0%{transform:translateY(0)}100%{transform:translateY(2400px)}}
@media (prefers-color-scheme: light){
.g0{stop-color:#efece7}
.g1{stop-color:#dcd8d1}
.edge{stop-color:#cfccc6}
.glow{stop-color:#e37800}
.grid{stroke:#2a2f35;stroke-opacity:.09}
.major{stroke:#2a2f35;stroke-opacity:.16}
.e0{stop-color:#c87414;stop-opacity:.6}
.e1{stop-color:#c87414;stop-opacity:.25}
.trace{stroke:#c87414;stroke-opacity:.3}
.node{fill:#ece9e4;stroke:#c87414;stroke-opacity:.55}
.pulse{stroke:#c25a00;stroke-width:3.6}
.f0{stop-color:#b96500;stop-opacity:.07}
.f1{stop-color:#b96500;stop-opacity:.03}
.bed{fill:#e37800;opacity:.07}
.kart{stroke:#d06400}
.ember{fill:#c86400}
.mote{fill:#c25a00}
.band{stop-color:#b96500}
}
</style>
<defs>
<radialGradient id="ground" cx="55%" cy="40%" r="80%"><stop offset="0%" class="g0"/><stop offset="100%" class="g1"/></radialGradient>
<radialGradient id="vignette" cx="50%" cy="45%" r="75%"><stop offset="45%" class="edge" stop-opacity="0"/><stop offset="100%" class="edge" stop-opacity=".55"/></radialGradient>
<linearGradient id="edge" x1="0" y1="0" x2="0" y2="1"><stop offset="0%" class="e0"/><stop offset="100%" class="e1"/></linearGradient>
<linearGradient id="fill" x1="0" y1="0" x2="0" y2="1"><stop offset="0%" class="f0"/><stop offset="100%" class="f1"/></linearGradient>
<radialGradient id="glow" cx="0%" cy="100%" r="60%"><stop offset="0%" class="glow" stop-opacity=".24"/><stop offset="100%" class="glow" stop-opacity="0"/></radialGradient>
<radialGradient id="glow2" cx="100%" cy="100%" r="60%"><stop offset="0%" class="glow" stop-opacity=".16"/><stop offset="45%" class="glow" stop-opacity=".06"/><stop offset="100%" class="glow" stop-opacity="0"/></radialGradient>
<linearGradient id="band" x1="0" y1="0" x2="0" y2="1"><stop offset="0%" class="band" stop-opacity="0"/><stop offset="50%" class="band" stop-opacity=".1"/><stop offset="100%" class="band" stop-opacity="0"/></linearGradient>
<filter id="halo" x="-20%" y="-20%" width="140%" height="140%"><feGaussianBlur in="SourceGraphic" stdDeviation="0.8" result="blur"/><feMerge><feMergeNode in="blur"/><feMergeNode in="SourceGraphic"/></feMerge></filter>
<filter id="soft" x="-40%" y="-40%" width="180%" height="180%"><feGaussianBlur stdDeviation="4"/></filter>
<clipPath id="left"><path d="${PANELS[0]}"/></clipPath>
<clipPath id="right"><path d="${PANELS[2]}"/></clipPath>
<pattern id="fine" width="40" height="40" patternUnits="userSpaceOnUse"><path class="grid" d="M40 0H0V40"/></pattern>
<pattern id="coarse" width="200" height="200" patternUnits="userSpaceOnUse"><path class="major" d="M200 0H0V200"/></pattern>
</defs>
<rect class="ground" width="100%" height="100%"/>
<rect width="100%" height="100%" fill="url(#fine)"/>
<rect width="100%" height="100%" fill="url(#coarse)"/>
<rect width="100%" height="100%" fill="url(#glow)"/>
<rect width="100%" height="100%" fill="url(#glow2)"/>
${middle()}
${side(0)}
${side(2)}
${embers()}
<rect class="scan" y="-240" width="100%" height="240" fill="url(#band)"/>
<rect width="100%" height="100%" fill="url(#vignette)"/>
</svg>`
}

// A pane docked at the right (a file, the T7 Companion panel) narrows the
// scene to what is left of it, and the column with it: nothing to redraw.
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
