#!/bin/sh
# Rebuilds the three game-footage clips the demo plays (assets/montage.mp4,
# assets/work.mp4, assets/play.mp4). They are cut from local recordings and kept
# out of git; set the four recordings below, then run from docs/demo:
#
#   RAW_SESSION=... CLIP_HELI=... CLIP_ZIPLINE=... CLIP_SHELLSHOCK=... sh footage.sh
#
# RAW_SESSION     the full teddy-bear session: Claude Code at work, then the map in game
# CLIP_HELI       the helicopter crash (from the BO1 campaign)
# CLIP_ZIPLINE    the zipline travel (from the BO3 campaign)
# CLIP_SHELLSHOCK the shellshock recovery animation (from the MW3 campaign)
#
# The timings are those of the recordings the demo was made from.
set -eu
: "${RAW_SESSION:?set RAW_SESSION}" "${CLIP_HELI:?set CLIP_HELI}"
: "${CLIP_ZIPLINE:?set CLIP_ZIPLINE}" "${CLIP_SHELLSHOCK:?set CLIP_SHELLSHOCK}"

ENC="-c:v libx264 -crf 17 -preset medium -pix_fmt yuv420p -r 30"
SC="scale=1920:1080:force_original_aspect_ratio=increase,crop=1920:1080,fps=30,format=yuv420p,settb=1/30"

# Montage, silent: helicopter (slowed to 0.6x), zipline, shellshock; 0.5 s crossfades.
# 9.13 s; the fades are centred on 3.08 and 5.98 s (compositions/montage.html).
ffmpeg -v error -y \
  -ss 33.6 -t 2.0 -i "$CLIP_HELI" -ss 2.2 -t 3.4 -i "$CLIP_ZIPLINE" -ss 3.0 -t 3.4 -i "$CLIP_SHELLSHOCK" \
  -filter_complex "[0:v]setpts=(PTS-STARTPTS)/0.6,$SC,trim=0:3.333,setpts=PTS-STARTPTS[v0];\
[1:v]$SC,setpts=PTS-STARTPTS[v1];[2:v]$SC,setpts=PTS-STARTPTS[v2];\
[v0][v1]xfade=transition=fade:duration=0.5:offset=2.833[x1];\
[x1][v2]xfade=transition=fade:duration=0.5:offset=5.733[v]" \
  -map "[v]" -an $ENC assets/montage.mp4

# The agent at work: 7.5 minutes of the session, sped up to 4 s (played at 0.667x).
ffmpeg -v error -y -ss 96 -t 452 -i "$RAW_SESSION" -an -vf "setpts=PTS/113,$SC" $ENC assets/work.mp4

# In game: the three bears and what follows, with the game's sound.
# Each bear vanishes at 4.4, 7.3 and 9.6 s of this clip (compositions/play.html).
ffmpeg -v error -y \
  -ss 797.0 -t 4.9 -i "$RAW_SESSION" -ss 809.0 -t 3.0 -i "$RAW_SESSION" -ss 813.6 -t 6.4 -i "$RAW_SESSION" \
  -filter_complex "[0:v]$SC,setpts=PTS-STARTPTS[v0];[1:v]$SC,setpts=PTS-STARTPTS[v1];[2:v]$SC,setpts=PTS-STARTPTS[v2];\
[0:a:0]aresample=48000,asetpts=PTS-STARTPTS[a0];[1:a:0]aresample=48000,asetpts=PTS-STARTPTS[a1];\
[2:a:0]aresample=48000,asetpts=PTS-STARTPTS[a2];\
[v0][a0][v1][a1][v2][a2]concat=n=3:v=1:a=1[v][ac];[ac]loudnorm=I=-18:TP=-2,aresample=48000[a]" \
  -map "[v]" -map "[a]" $ENC -c:a aac -b:a 160k assets/play.mp4

echo "footage rebuilt: assets/montage.mp4 assets/work.mp4 assets/play.mp4"
