# First-person clips for a gun that has none: the hands and the arms

Referenced from `plugin/skills/animation/SKILL.md`. Read that file first; the export, with no Maya, is in `xanim-from-script.md`. One gun was made this way, by scripts: its pickup, both reloads, aim and fire were played in game, solo. Co-op, other fields of view, a second gun and the right hand leaving its grip weren't tried.

## Contents

- [Every clip plays halfway: the aim clips hold too many bones](#every-clip-plays-halfway-the-aim-clips-hold-too-many-bones)
- [Parts are a function of the time, hands never are](#parts-are-a-function-of-the-time-hands-never-are)
- [Start from captured hands](#start-from-captured-hands)
- [Solve the hand first, then the arm back from it](#solve-the-hand-first-then-the-arm-back-from-it)
- [What a player expects of a gesture](#what-a-player-expects-of-a-gesture)
- [Parts that jump, slide or cross the screen](#parts-that-jump-slide-or-cross-the-screen)
- [Check by numbers, then by eye](#check-by-numbers-then-by-eye)

## Every clip plays halfway: the aim clips hold too many bones

The gun is right at rest. As soon as a clip plays, the gun and the hands go half the way, and the hand stops beside what it should hold. Nothing at the link, nothing in the log. The game keeps `adsUpAnim` and `adsDownAnim` as a layer over the others, from the hip too: with every bone in them, each bone is the average of the clip and the rest pose.

**`ads_up` and `ads_down` hold `tag_view` and `tag_torso` only.** Every other clip, `ads_fire` included, is written from the hip, and the torso carries the gun to the eye. To confirm the cause on your gun, lay a picture of the game over a preview blended half with the rest pose: they match.

## Parts are a function of the time, hands never are

A lid, a magazine, a lever: one function of the time that gives a matrix per bone and frame. Nothing more is needed.

Keyed by a script, a hand bends 70° at the wrist and keeps one frozen shape. Solved finger by finger until each touches, it has an exact contact and a pose no hand takes. Write **what the hand does** instead ("the left hand holds the magazine from frame 12 to 40"), and get the pose from real hands.

## Start from captured hands

- **Take gestures from clips made for BO3's own arms**, those whose parts fall where your gun's do, and mix them: one gun's magazine, another's bolt. Tell each wrist in the gun's axes, with the right-hand grips brought together.
- **Take the fingers from a library of real hands**: read the left hand of every reload, inspect and raise clip, and keep the poses farthest from those already kept. For each thing held, try them all, moving and turning the wrist only, until the pads of the fingers touch the surface and nothing is inside it; then let each finger give 12° at most.
- **The mod tools alone hold few**: 139 first-person clips in `xanim_export/t7_viewmodels`, 12 of them reloads. Say so to a modder who has no other source, and read the terms of a pack before taking its hands.
- **Lock the hand to the object** while it holds it: computed apart, it slips.
- **Blend fingers joint by joint, each against its parent.** Blended from the wrist, they fold the wrong way halfway through.
- **Compute the way between two holds too**: a straight blend goes through the gun. Open the hand, go round the parts, close.

## Solve the hand first, then the arm back from it

The hand is fixed by what it holds. What is left to choose, on each frame, is where the shoulder is and which way the elbow looks:

| | Rule |
|---|---|
| elbow | a hinge: one axis, one way, never quite straight |
| wrist, hand against forearm | 36° at most. Captured clips go to 60°, and a player saw a broken wrist there |
| shoulder | free, as it is out of the picture |
| the sleeve's cut end | never in the picture |

Choose the best series over the whole clip, not frame by frame, or the elbow jumps. To ease a wrist without losing the hold, turn the hand about the ends of its fingers, and let the arm follow.

## What a player expects of a gesture

- A partial reload doesn't cock the gun; an empty one does.
- Every gesture has a real part to act on. Nothing opens by itself: a hand lifts the cover.
- A thing doesn't appear: it is picked up, carried, laid.
- In a longer scene, one action at a time, its cause seen before it, and half a second at least on each pose that must be read.

## Parts that jump, slide or cross the screen

- **A belt or a chain shakes back and forth while nothing moves.** Identical links are often placed modulo the length of their pattern, since the picture is the same. But a position that comes back through zero can be `-1e-17`, whose remainder by 2 is 2 in Python, and the links jump a whole step from one frame to the next, which the game interpolates. Follow each link over the whole clip, recycle it only while it is hidden, and end on the idle's places.
- **A part hidden near the camera flashes across the screen**: between two frames the game interpolates its way out. Keep it on a bone of its own, thousands of units away.
- **What is drawn on the skin slides** if it is carried by other bones than the hand's, or by the same with other parents.
- **All that is held is drawn over the world.** A hand that should pass behind an object of the map passes in front: for the length of the hold, draw that object with the hands too.

## Check by numbers, then by eye

On every frame: the pads within 1 mm of the surface on a still hold, no more than 7 mm of hand inside the gun, the wrist under its 36°, and no bone that moves and comes straight back on the next frame, unless a blow is meant.

Then look at every hold close up **from two sides**, and at the player's view frame by frame: the numbers missed a thumb caught under a closing cover. Draw that view with the field of view the game gives the hands, which isn't the player's: 100 wide when the player's was 120 (measured on one gun). At another width the preview shows another pose.
