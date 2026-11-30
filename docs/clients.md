# Connecting an MCP client to t7kb

After installing (see the [README](../README.md)), every client runs the same thing: **`t7kb mcp`** as a stdio MCP server, pointed at your installed binary. Replace `/path/to/t7kb` below (Windows: `C:\path\to\t7kb.exe`).

**Claude Code** — the plugin starts the server itself, from `%LOCALAPPDATA%\t7kb\t7kb.exe`, where the installer puts it; its tools are named `mcp__plugin_t7kb_t7kb__<tool>`. Don't also register it with `claude mcp add`: each tool would come twice (`/t7kb:setup-or-update` removes such a registration). Without the plugin:
```bash
claude mcp add t7kb -- "/path/to/t7kb" mcp
```
Always quote the path, even on one line — on Windows this command runs through a POSIX-style shell, which silently drops backslashes before non-special letters in an unquoted argument (`C:\Users\you\t7kb.exe` becomes `C:Usersyout7kb.exe`), registering a broken command.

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
