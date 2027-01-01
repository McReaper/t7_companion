# A gun as the other players see it: the world model and the left hand

Referenced from `plugin/skills/assets/SKILL.md`. Read that file first. The player who holds the gun never sees any of this, and the link says nothing: look at it in third person (`CameraSetPosition`, `CameraActivate`, **t7kb:debugging**). Measured in game, solo, unless a line says otherwise.

## The gun floats beside the hand: a view model used as `worldModel`

The game hangs the world gun by its `tag_weapon`. Treyarch puts that tag at the top of the pistol grip, just behind the trigger; a ported view model has it several inches further ahead. On 35 world models of Treyarch's (ported from Black Ops II), against the guns of one ported pack:

| From `tag_weapon`, in inches | Treyarch's | The pack's |
|---|---|---|
| height of the bore (`tag_flash` z) | 2.4 to 4.8 | 48 of 51 outside, most at 0 to 1.3 |
| foot of the grip, x | -1.8 to 0.2 | the trigger about 6.6 too far back |

The 48 are the guns whose world model is their view model. **Read `tag_flash` in your model first** (`exportx -f <model>.xmodel_bin -m export` gives the bones): a bore outside 2 to 5 is this fault. Shift the whole model, its tags included, until the grip is where Treyarch's is on a gun of the same kind. A minigun and a shield are held otherwise and don't count.

## The left hand holds air: the fields come from the donor gun

`ikLeftHandOffsetF`, `R`, `U` and `ikLeftHandRotationP`, `Y`, `R` (Left-Hand Grip Adjustment in APE) move the left hand of the third-person animation, and a weapon file copied from another gun brings that gun's values.

- **The offset moves the wrist**: F ahead, U up, and R to the gun's **left**, the other way round from its name. The rotation then turns the hand about the wrist.
- **At 0, with `playerAnimType` `default`, the hand is by the magazine, already closed round an upright cylinder.** An upright front grip needs a move and hardly any turn.
- **The arm has an end, and nothing says so.** It is 20.5 inches from shoulder to wrist, the shoulder about `(-4.8, 10.2, 5.1)` from `tag_weapon`. Asked for more, the hand stops beside the grip whatever the values. Bring the grip closer on the world model: nobody compares it with the view model.

**Measure, don't tune by eye**: a hand that looks right from one side is often wrong from the other. With the six fields at 0, read `GetTagOrigin` of `j_mid_le_2` and the other finger bones in a client script, in the axes of `tag_weapon_right`: that is where the game has put the fingers. Then work out the offset and the turn that lay them a finger's thickness from the grip, with the arm short of its full length and the forearm clear of the magazine. One reading then gave the values within 0.1 inch.

- A client script can't print to the log: hand the numbers over by a dvar (**t7kb:debugging**), in short lines, since an `IPrintLn` of some 300 characters comes out empty.
- To compare several settings in one link, put copies of the weapon in a test GDT and have a script show them in turn.

## Small parts vanish a few steps away: the automatic LODs

Chains, rivets and sights are gone at four feet, and on a view model at once. An xmodel copied from a template has every `autogen…Lod` on, down to 1% of the triangles. With all of them at 0 the gun stays whole. There are never more than a few guns in players' hands; the cost with four players wasn't measured. The fields are on this skill's page on LODs.
