# Builds compositions/intro.html and compositions/ending.html (the wall between idea and map).
# Run from docs/demo.
B, S_, A, M, SND = "#2f6b4f", "#9a5a1c", "#4b3f80", "#2f5d8a", "#7a2f45"   # build, scripts, assets, map, sound
# rows bottom -> top, alternating 2 and 3 bricks so the joints are staggered like a real wall
rows = [[("the linker", B), ("zone files", B)],
        [("GSC", S_), ("CSC", S_), ("APE", A)],
        [("asset lists", B), ("sound aliases", SND)],
        [("GDTs", A), ("xanims", A), ("Radiant", M)],
        [("techsets", A), ("fastfiles", B)]]
CY = 600                                  # the line the eye follows: idea -> map
X0, W, GAP, RH = 660, 600, 6, 70
H = len(rows) * RH + (len(rows) - 1) * GAP
TOP = CY - H // 2
bricks = []
for r, names in enumerate(rows):
    n = len(names)
    bw = (W - GAP * (n - 1)) / n
    y = TOP + (len(rows) - 1 - r) * (RH + GAP)
    for i, (name, col) in enumerate(names):
        bricks.append((len(bricks), name, col, round(X0 + i * (bw + GAP)), y, round(bw)))
N = len(bricks)

BRICK_CSS = """    .brick {
      position: absolute;
      height: %dpx;
      border-top: 4px solid rgba(255, 255, 255, 0.2);
      color: #ffffff;
      font-family: "League Gothic", sans-serif;
      font-size: 54px;
      line-height: %dpx;
      text-align: center;
      text-transform: uppercase;
      white-space: pre;
    }""" % (RH, RH - 4)


def brick_html(p):
    return "\n".join(
        '    <div id="%s-b%d" class="brick" style="left: %dpx; top: %dpx; width: %dpx; background: %s">%s</div>'
        % (p, k, x, y, w, c, n) for k, n, c, x, y, w in bricks)


SIDE_CSS = """    .side-label {
      position: absolute;
      top: %(label)dpx;
      font-family: "JetBrains Mono", monospace;
      font-size: 34px;
      color: #8f949c;
      white-space: pre;
    }
    .side-idea {
      position: absolute;
      left: 192px;
      top: %(idea)dpx;
      width: 420px;
      color: #ffb15c;
      font-family: "League Gothic", sans-serif;
      font-size: 88px;
      line-height: 1;
      text-transform: uppercase;
    }
    .side-map {
      position: absolute;
      left: 1328px;
      top: %(map)dpx;
      width: 400px;
      height: 225px;
      object-fit: cover;
      border: 4px solid #d6efff;
    }
    .path {
      position: absolute;
      left: 610px;
      top: %(path)dpx;
      width: 690px;
      height: 0;
      border-top: 5px dashed #d6efff;
    }
    .path-head {
      position: absolute;
      left: 1298px;
      top: %(head)dpx;
      width: 0;
      height: 0;
      border-top: 13px solid transparent;
      border-bottom: 13px solid transparent;
      border-left: 22px solid #d6efff;
    }""" % dict(label=CY - 160, idea=CY - 88, map=CY - 113, path=CY - 2, head=CY - 12)


def sides(p):
    return """    <div id="%(p)s-ideal" class="side-label" style="left: 192px">your idea</div>
    <div id="%(p)s-idea" class="side-idea">"A teddy-bear easter egg"</div>
    <div id="%(p)s-mapl" class="side-label" style="left: 1328px">your map</div>
    <img id="%(p)s-map" class="side-map" src="assets/map-still.png" alt="the teddy bear in game" />
    <div id="%(p)s-path" class="path"></div>
    <div id="%(p)s-head" class="path-head"></div>""" % dict(p=p)


def hl_css(i):
    return """    #%s {
      position: absolute;
      left: 192px;
      top: 96px;
      color: #ffffff;
      font-family: "League Gothic", sans-serif;
      font-size: 120px;
      line-height: 1;
      text-transform: uppercase;
      white-space: pre;
    }""" % i


ROOT_CSS = """    #root {
      position: absolute;
      inset: 0;
      background: #121416;
      overflow: hidden;
    }"""

INTRO_JS = """    const tl = gsap.timeline({ paused: true });
    // Read in order: the question (frame 0, the thumbnail), the idea, the map, the way between them
    tl.fromTo("#in-hl", { x: -24 }, { x: 0, duration: 0.6, ease: "power3.out" }, 0);
    tl.fromTo("#in-ideal, #in-idea", { opacity: 0, x: -40 }, { opacity: 1, x: 0, duration: 0.45, ease: "power3.out", stagger: 0.1 }, 0.7);
    tl.fromTo("#in-mapl, #in-map", { opacity: 0, x: 40 }, { opacity: 1, x: 0, duration: 0.45, ease: "power3.out", stagger: 0.1 }, 1.5);
    tl.fromTo("#in-path", { clipPath: "inset(0 100% 0 0)" }, { clipPath: "inset(0 0% 0 0)", duration: 0.6, ease: "power2.inOut" }, 2.3);
    tl.fromTo("#in-head", { opacity: 0, x: -10 }, { opacity: 1, x: 0, duration: 0.2, ease: "power2.out" }, 2.85);
    // ...then the mod tools stack up across the way, bottom row first, slowly enough to read
    for (let k = 0; k < NBRICKS; k++) {
      tl.fromTo("#in-b" + k, { y: -200, opacity: 0 }, { y: 0, opacity: 1, duration: 0.3, ease: "power2.in" }, 3.6 + k * 0.17);
    }
    window.__timelines["intro"] = tl;""".replace("NBRICKS", str(N))

ENDING_JS = """    const tl = gsap.timeline({ paused: true });
    // Transition in: arrives just after the previous scene has cleared
    tl.fromTo("#root", { opacity: 0, filter: "blur(10px)" }, { opacity: 0, filter: "blur(10px)", duration: 0.18, ease: "none" }, 0);
    tl.fromTo("#root", { opacity: 0, filter: "blur(10px)" }, { opacity: 1, filter: "blur(0px)", duration: 0.25, ease: "power2.out", immediateRender: false }, 0.18);

    // 1. The same wall is back across the way... and it falls away, top row first
    for (let k = LAST, i = 0; k >= 0; k--, i++) {
      const spin = ((k * 37) % 41) - 20;   // deterministic tumble, -20..20 deg
      tl.fromTo("#end2-b" + k, { y: 0, rotation: 0 },
        { y: 1150, rotation: spin, duration: 0.55, ease: "power2.in", immediateRender: false }, 0.8 + i * 0.06);
    }
    // 2. The way is clear: one sentence is typed above it
    tl.fromTo("#end2-bar", { scaleX: 0 }, { scaleX: 1, duration: 0.3, ease: "power3.out" }, 2.1);
    tl.fromTo("#end2-text", { clipPath: "inset(0 100% 0 0)" }, { clipPath: "inset(0 0% 0 0)", duration: 0.6, ease: "steps(28)" }, 2.35);
    // 3. Enter: the dashed way becomes a solid line to the map
    tl.fromTo("#end2-caret", { scale: 1 }, { scale: 1.4, duration: 0.1, yoyo: true, repeat: 1, ease: "power2.out" }, 3.05);
    tl.fromTo("#end2-solid", { clipPath: "inset(0 100% 0 0)" }, { clipPath: "inset(0 0% 0 0)", duration: 0.35, ease: "power2.inOut" }, 3.05);
    tl.fromTo("#end2-path", { opacity: 1 }, { opacity: 0, duration: 0.2, immediateRender: false }, 3.3);
    tl.fromTo("#end2-head", { scale: 1 }, { scale: 1.5, duration: 0.12, yoyo: true, repeat: 1, ease: "power2.out", immediateRender: false }, 3.4);
    // 4. Only then the line that says it, alone on screen
    tl.fromTo("#end2-hl", { clipPath: "inset(0 100% 0 0)" }, { clipPath: "inset(0 0% 0 0)", duration: 0.5, ease: "power3.out" }, 3.6);
    // Transition out: clears as the end card rises
    tl.fromTo("#root", { opacity: 1 }, { opacity: 0, duration: 0.3, ease: "power2.in", immediateRender: false }, 5.5);
    window.__timelines["ending"] = tl;""".replace("LAST", str(N - 1))

BAR_CSS = """    #end2-bar {
      position: absolute;
      left: 620px;
      top: %dpx;
      width: 672px;
      height: 72px;
      padding: 0 24px;
      background: #1f1b17;
      border-left: 6px solid #f7861c;
      font-family: "JetBrains Mono", monospace;
      font-size: 34px;
      line-height: 72px;
      color: #e8e6e3;
      white-space: pre;
      transform-origin: 0%% 50%%;
    }
    #end2-caret {
      color: #f7861c;
      font-weight: 700;
    }
    #end2-solid {
      position: absolute;
      left: 610px;
      top: %dpx;
      width: 690px;
      height: 5px;
      background: #d6efff;
    }""" % (CY - 96, CY - 2)

intro = "\n".join([
    "<template>", "  <style>", ROOT_CSS, hl_css("in-hl"), SIDE_CSS, BRICK_CSS, "  </style>",
    '  <div id="root" data-composition-id="intro" data-width="1920" data-height="1080">',
    '    <div id="in-hl">Between your idea and your map:</div>',
    sides("in"), brick_html("in"), "  </div>", "  <script>", INTRO_JS, "  </script>", "</template>", ""])
ending = "\n".join([
    "<template>", "  <style>", ROOT_CSS, hl_css("end2-hl"), SIDE_CSS, BRICK_CSS, BAR_CSS, "  </style>",
    '  <div id="root" data-composition-id="ending" data-width="1920" data-height="1080">',
    "    <div id=\"end2-hl\">Now there's just a sentence.</div>",
    sides("end2"), brick_html("end2"),
    '    <div id="end2-bar"><span id="end2-caret">›</span> <span id="end2-text">add a teddy bear easter egg</span></div>',
    '    <div id="end2-solid"></div>',
    "  </div>", "  <script>", ENDING_JS, "  </script>", "</template>", ""])
open("compositions/intro.html", "w", encoding="utf-8").write(intro)
open("compositions/ending.html", "w", encoding="utf-8").write(ending)
print(N, "bricks; wall y", TOP, "-", TOP + H, "; centre line", CY)
