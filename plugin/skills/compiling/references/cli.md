# `t7kb build` — the shell fallback

Referenced from `plugin/skills/compiling/SKILL.md`. Read that file first — this is for when no MCP server is registered this session, or you want the CLI's `--verbose` output.

`t7kb build` runs the same pipeline as the MCP tool, every gotcha `SKILL.md` describes handled, and prints a compact per-stage summary instead of the hundreds of lines each tool spews; `--json` gives the report the MCP tool returns. `t7kb build --help` lists every flag.

```
t7kb build zm_mymap                          # usermap: compile,light,link (reads $TA_TOOLS_PATH)
t7kb build zm_mymap --stages link            # script-only iteration — just re-link
t7kb build my_mod --mod --stages link        # a mod's zone
t7kb build zm_mymap --stages link,run --dvar developer=2   # relink, then play; t7kb game log reads what it printed
```

It exits non-zero when a stage fails and prints the parsed error (a linker `SCRIPT ERROR … line N`, the dialog the game stopped on): hand that to **t7kb:debugging**.

## Is my copy packed? Measure the Fast File

Without `t7kb:zone_explain`, append a few KB of junk to the file, relink, and compare the `.ff` size before and after:

- **delta 0** → the linker is not packing your file at all; you need the stock CSV line commented (`SKILL.md`, *Overriding a stock asset*).
- **delta > 0** → it *is* in the build, and your bug is elsewhere.

The measurement works for any raw asset — animtrees, animtables, behavior trees, scripts.
