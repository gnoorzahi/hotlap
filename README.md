# hotlap

Your Mac complains when it gets hot.

Monitors CPU temperature via the SMC and provides increasingly dramatic audio commentary as things heat up. The hotter your Mac gets, the more panicked it becomes.

## Temperature Levels

| Temperature | Level | Behavior |
|---|---|---|
| < 40C | Chill | Calm, content observations |
| 40-55C | Warm | Mild concern, "is someone cooking?" |
| 55-70C | Hot | Genuine worry, suggests closing Chrome tabs |
| 70-80C | Very Hot | Panic, "you could fry an egg on me!" |
| 80-90C | Critical | Full alarm, alien voice, calls 911 |
| 90C+ | MELTDOWN | Screaming, existential crisis |

Uses macOS `say` command with different voices and speech rates per level (calm Samantha -> panicked Zarvox).

## Requirements

- macOS on Apple Silicon or Intel Mac
- `sudo` (for SMC access)
- Go 1.21+ (if building from source)

## Install

Download from the [latest release](https://github.com/gnoorzahi/hotlap/releases/latest).

Or build from source:

```bash
go install github.com/gnoorzahi/hotlap@latest
sudo cp "$(go env GOPATH)/bin/hotlap" /usr/local/bin/hotlap
```

## Usage

```bash
# Start monitoring (speaks when temp crosses thresholds)
sudo hotlap

# Quiet mode (terminal output only, no audio)
sudo hotlap --quiet

# Also monitor GPU temperature
sudo hotlap --gpu

# Poll every 5 seconds instead of default 3
sudo hotlap --interval 5

# Only start reacting at 55C instead of default 40C
sudo hotlap --threshold 55
```

## How it works

1. Reads CPU/GPU temperature directly from the SMC (System Management Controller) via IOKit
2. Maps temperature to one of 6 panic levels
3. Uses macOS `say` with escalating voices and speech rates
4. Nags you every 30 seconds if temperature stays high

## License

MIT
