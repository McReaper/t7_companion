# Publish uploads `zone/` as it is: link fresh, shrink your images, keep `workshop.json`

Referenced from `plugin/skills/compiling/SKILL.md`. Read that file first.

## The upload is the whole `zone/` folder

The Launcher's Publish uploads the whole `usermaps/<map>/zone/` folder (verified in the install), and the linker only appends to a `.xpak`: what each link replaces stays in it, read by nothing (verified on a real build: 93 MB of a 325 MB `.xpak`). `t7kb:zone_contents` without a line gives the upload and the dead data its `.xpak` carries; link the build you publish with `t7kb:build` `fresh_xpak` (CLI `--fresh-xpak`). Deleting the `.xpak` files by hand works only for the languages you then relink.

Before publishing: every language you ship linked again (**t7kb:localization**), and one run from the game's own menu, not from the mod tools: some faults show only there (**t7kb:scripting**).

## Images are most of what is left

Images are most of the rest, and their data doesn't compress in the `.xpak`. Each `mipBase` step down (APE's *Mipmap Base Size*, `1/1` → `1/2` → `1/4` → `1/8`) halves width and height and leaves a quarter of the streamed bytes (verified on a real build: a 4K colour map 22.4 → 5.6 → 1.4 MB). `t7kb:zone_contents` with `images` ranks your GDTs and images by what a step saves; set it with `t7kb:gdt_edit` (a batch per GDT), relink, and check them in game. `doNotResize` locks an image's size; stock GDTs aren't editable.

## `workshop.json` ties the map to its Workshop page

Publish writes `usermaps/<map>/zone/workshop.json`: title, description, tags, the thumbnail's path, and `PublisherID`, the page it updates (verified in the Launcher and in a published map). So a second Publish updates the same page, and players keep their subscription.

- **Back it up, or commit it.** Without it, Publish makes a second page, and the players of the first get no update. Lost, write it back with the page's own number, the `id=` of its address, as `PublisherID` (community guide, t7kb 0.60).
- **`Error retrieving item data from the Steam Workshop.`**: the page `PublisherID` names was deleted, or isn't this Steam account's. Delete `workshop.json` only then, or to publish a separate copy on purpose (several community threads).

## A failed upload is usually the thumbnail (community threads)

`Error updating Steam Workshop item. Error code: N` gives Steam's own number (meanings from Steamworks' documentation):

| Code | What it says | Look at |
|---|---|---|
| 25 | the thumbnail is over 1 MB, or the Steam Cloud is full | save it as a small JPG or PNG; 512×512 is what mappers use |
| 9 | the thumbnail or the folder can't be read | the path in `workshop.json`'s `Thumbnail`: the image was moved or renamed |
| 8 | the thumbnail is under 16 bytes | an empty file |
| 15 | the account doesn't own the game | the account signed in to Steam |

The thumbnail is the one file Publish asks for; `previewimage.png` is the picture the game's own lobby shows (community). `Could not initialize Steam` means that the Launcher was started without Steam: start it from the Steam library.
