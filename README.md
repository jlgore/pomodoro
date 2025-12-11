# Pomodoro Timer TUI

A beautiful terminal-based Pomodoro timer built with Charm's Bubble Tea and Lip Gloss.

## Features

- Customizable work and break durations
- Customizable messages for work and break sessions
- Beautiful animations with rotating emojis
- Color-coded timer states (work vs break)
- Progress bar visualization
- Session tracking
- Configurable long breaks after multiple sessions

## Installation

### Option 1: Download Pre-built Binary (Recommended)

Download the latest release for your platform from the [Releases page](https://github.com/jlgore/pomodoro/releases).

Available platforms:
- Linux (x86_64, arm64)
- macOS (x86_64, arm64)
- Windows (x86_64)

Extract the archive and move the binary to your PATH:

```bash
# Linux/macOS
tar -xzf pomodoro_*.tar.gz
sudo mv pomodoro /usr/local/bin/

# Windows
# Extract the .zip file and add pomodoro.exe to your PATH
```

### Option 2: Build from Source

Requires Go 1.21 or later:

```bash
git clone https://github.com/jlgore/pomodoro.git
cd pomodoro
go build -o pomodoro .
```

## Usage

### Run the Timer

Start the timer with default settings:
```bash
./pomodoro
```

### Timer Controls

- `Space` or `P` - Start/Pause the timer
- `R` - Reset current session
- `S` - Skip to next session
- `Q` or `Ctrl+C` - Quit

### CLI Commands

Manage your configuration from the command line:

```bash
# Write default configuration
./pomodoro config write defaults

# Set a specific config value
./pomodoro config set work_duration 30
./pomodoro config set break_duration 10
./pomodoro config set work_message "Time to focus!"
./pomodoro config set break_message "Take a break!"

# Get help
./pomodoro help
```

## Configuration

The configuration file is automatically created at `~/.config/pomodoro/config.json` on first run.

You can manage the configuration in two ways:
1. **CLI commands** (recommended): Use `./pomodoro config set` commands shown above
2. **Manual editing**: Edit `~/.config/pomodoro/config.json` directly

Default values:
```json
{
  "work_duration": 25,
  "break_duration": 5,
  "long_break_duration": 15,
  "sessions_until_long_break": 4,
  "work_message": "Focus time! Let's get things done.",
  "break_message": "Time to relax and recharge!"
}
```

Available config options:
- `work_duration` - Work session duration (minutes)
- `break_duration` - Short break duration (minutes)
- `long_break_duration` - Long break duration (minutes)
- `sessions_until_long_break` - Number of work sessions before a long break
- `work_message` - Custom message displayed during work sessions
- `break_message` - Custom message displayed during break sessions

## How It Works

1. Work sessions and breaks alternate automatically
2. After completing the configured number of work sessions, you get a longer break
3. The timer changes colors and emojis based on the current session type
4. A progress bar shows how much time has elapsed in the current session

Enjoy your productive Pomodoro sessions!
