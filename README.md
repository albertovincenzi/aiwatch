# aiwatch

Watch the Claude, Codex and ChatGPT processes on your Mac: how much CPU and memory they use, how much of your subscription plan is left, and kill the ones you do not need.

It runs as a terminal UI or as an item in the macOS menu bar.

## Install

```sh
brew install albertovincenzi/tap/aiwatch
```

Or download an archive from the [releases](https://github.com/albertovincenzi/aiwatch/releases) (macOS and Linux, amd64 and arm64). The checksum file has a keyless Sigstore signature.

To update:

```sh
brew update && brew upgrade aiwatch
```

## Terminal UI

```sh
aiwatch
```

The screen refreshes every 2 seconds. It shows:

- one summary line per app: process count, CPU (share of all cores), memory (share of RAM) and the age of the oldest process, with a trend line on terminals 150 columns or wider;
- the plan usage of Claude and Codex, one bar per limit window with its reset time;
- a RAM map of the memory each app uses;
- the processes, grouped by program. Processes younger than 15 seconds get a ✦.

| Key | Action |
|-----|--------|
| `↑` `↓` | move |
| `→` `enter` | open a group |
| `←` | close a group |
| `s` | sort by CPU, memory or age |
| `f` | filter by app |
| `k` | send SIGTERM (asks for confirmation) |
| `K` | send SIGKILL (asks for confirmation) |
| `q` | quit |

## Menu bar (macOS)

```sh
aiwatch --menubar
```

The menu bar shows the Claude logo and the OpenAI logo, each followed by the plan usage of its fullest limit window, for example `30%` and `6%`. A `–` means the usage is unknown.

The menu has:

- one submenu per app, with its CPU and memory and up to 6 entries that send SIGTERM to a process or group;
- the limit windows of Claude and Codex with their reset times;
- **Quit aiwatch**.

### Start at login

```sh
aiwatch --autostart     # install a LaunchAgent and start the menu bar now
aiwatch --no-autostart  # remove it
```

The LaunchAgent is `~/Library/LaunchAgents/com.aiwatch.menubar.plist`. It stores the path of the binary, so run `aiwatch --autostart` again after you move the binary. **Quit aiwatch** stays quit until the next login.

## Plan usage

| App | Source | Refresh |
|-----|--------|---------|
| Claude | The usage endpoint that Claude Code's `/usage` calls (`api.anthropic.com/api/oauth/usage`), with the OAuth token of Claude Code from the macOS Keychain item `Claude Code-credentials` | every 5 minutes |
| Codex | The `rate_limits` that Codex writes in its session files, `~/.codex/sessions/**/*.jsonl`. No network, no token | every minute |

Notes:

- The Claude endpoint is not documented and can change. If it fails, aiwatch keeps the last good value; on the first failure the Claude usage shows `–`.
- You must be logged in to Claude Code with a subscription, not an API key.
- The token is only sent to `api.anthropic.com`. aiwatch does not store it.
- The Codex numbers come from your last Codex session. A window that has already reset is hidden, because its number is stale. It comes back when you use Codex again.
- ChatGPT has no plan limit to show.
- On Linux, only the Codex usage is available.

## Other flags

```sh
aiwatch --version
```

## Build from source

```sh
go build .
go test -race ./...
```

The menu bar needs CGO on macOS. The Linux build does not use CGO.

## License

MIT. The Claude and OpenAI logos are trademarks of Anthropic and OpenAI.
