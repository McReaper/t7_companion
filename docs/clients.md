# Connecting an MCP client to t7kb

After installing (see the [README](../README.md)), every client runs the same thing: **`t7kb mcp`** as a stdio MCP server, pointed at your installed binary. Replace `/path/to/t7kb` below (Windows: `C:\path\to\t7kb.exe`).

**Claude Code** — the plugin starts the server itself, from `%LOCALAPPDATA%\t7kb\t7kb.exe`, where the installer puts it; its tools are named `mcp__plugin_t7kb_t7kb__<tool>`. Don't also register it with `claude mcp add`: each tool would come twice (`/t7kb:setup-or-update` removes such a registration). Without the plugin:
```bash
claude mcp add t7kb -- "/path/to/t7kb" mcp
```
Always quote the path, even on one line — on Windows this command runs through a POSIX-style shell, which silently drops backslashes before non-special letters in an unquoted argument (`C:\Users\you\t7kb.exe` becomes `C:Usersyout7kb.exe`), registering a broken command.

The plugin can also dress Claude Code in Black Ops III's look, off until you turn it on (a session asks once, and again until you answer): in the desktop app, its colors, a scene behind the conversation and framed messages (the mobile app draws the scene alone); in the terminal, embers behind the window, its own welcome and working words, framed prompts, replies and code, and a status line. `/config`, search `t7kb`: *BO3 look · t7kb* turns it on, as does `/plugin configure t7kb@t7-reapy`. `/theme` lists its two terminal themes, *Black Ops III* and *Black Ops III (light)*, which color Claude Code's own accent, borders and spinner; inline code keeps the built-in theme's color, as Claude Code reads it from the built-in presets alone.

While Claude works, a band above the prompt lists the turn's t7kb calls, one line each, and goes once it answers; the transcript keeps one line summing up each run of calls (ctrl+o shows them raw). `/t7kb:panel` opens a panel beside the conversation with this turn's and the session's calls, each unfolding on a press into what it found, the build and the watch. A tip about the plugin, its tools and skills shows under the prompt in the terminal, above it in the apps.

**Codex** — `~/.codex/config.toml`:
```toml
[mcp_servers.t7kb]
command = "/path/to/t7kb"
args = ["mcp"]
```

**OpenCode** — `opencode.json`:
```json
{ "mcp": { "t7kb": { "type": "local", "command": ["/path/to/t7kb", "mcp"], "enabled": true } } }
```

**Copilot (VS Code)** — `.vscode/mcp.json`:
```json
{ "servers": { "t7kb": { "type": "stdio", "command": "/path/to/t7kb", "args": ["mcp"] } } }
```

**Cursor** — `.cursor/mcp.json`:
```json
{ "mcpServers": { "t7kb": { "command": "/path/to/t7kb", "args": ["mcp"] } } }
```
