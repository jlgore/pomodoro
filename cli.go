package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func handleConfigCommands(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: pomodoro config [write|set] [args...]")
	}

	subcommand := args[1]

	switch subcommand {
	case "write":
		return handleConfigWrite(args[2:])
	case "set":
		return handleConfigSet(args[2:])
	default:
		return fmt.Errorf("unknown config subcommand: %s", subcommand)
	}
}

func handleConfigWrite(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: pomodoro config write [defaults]")
	}

	if args[0] != "defaults" {
		return fmt.Errorf("unknown write target: %s", args[0])
	}

	// Write default config
	config := DefaultConfig()
	if err := SaveConfig(config); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	configPath, _ := getConfigPath()
	fmt.Printf("Default configuration written to: %s\n", configPath)
	fmt.Println("\nDefault values:")
	fmt.Printf("  work_duration: %d minutes\n", config.WorkDuration)
	fmt.Printf("  break_duration: %d minutes\n", config.BreakDuration)
	fmt.Printf("  long_break_duration: %d minutes\n", config.LongBreakDuration)
	fmt.Printf("  sessions_until_long_break: %d\n", config.SessionsUntilLongBreak)
	fmt.Printf("  work_message: %q\n", config.WorkMessage)
	fmt.Printf("  break_message: %q\n", config.BreakMessage)

	return nil
}

func handleConfigSet(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: pomodoro config set <key> <value>")
	}

	key := args[0]
	value := strings.Join(args[1:], " ")

	// Load existing config
	config, err := LoadConfig()
	if err != nil {
		fmt.Printf("Warning: Could not load existing config, using defaults: %v\n", err)
		config = DefaultConfig()
	}

	// Update the specified field
	switch key {
	case "work_duration":
		duration, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("invalid duration value: %s", value)
		}
		config.WorkDuration = duration
	case "break_duration":
		duration, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("invalid duration value: %s", value)
		}
		config.BreakDuration = duration
	case "long_break_duration":
		duration, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("invalid duration value: %s", value)
		}
		config.LongBreakDuration = duration
	case "sessions_until_long_break":
		sessions, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("invalid sessions value: %s", value)
		}
		config.SessionsUntilLongBreak = sessions
	case "work_message":
		config.WorkMessage = value
	case "break_message":
		config.BreakMessage = value
	default:
		return fmt.Errorf("unknown config key: %s\nValid keys: work_duration, break_duration, long_break_duration, sessions_until_long_break, work_message, break_message", key)
	}

	// Save the updated config
	if err := SaveConfig(config); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	configPath, _ := getConfigPath()
	fmt.Printf("Configuration updated: %s = %q\n", key, value)
	fmt.Printf("Config file: %s\n", configPath)

	return nil
}

func printVersion() {
	fmt.Printf("Pomodoro Timer version %s\n", version)
}

func printUsage() {
	fmt.Printf("Pomodoro Timer - A beautiful terminal-based Pomodoro timer (version %s)\n", version)
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  pomodoro                                    Start the timer")
	fmt.Println("  pomodoro config write defaults              Write default config")
	fmt.Println("  pomodoro config set <key> <value>           Set a config value")
	fmt.Println("  pomodoro version                            Show version information")
	fmt.Println()
	fmt.Println("Config keys:")
	fmt.Println("  work_duration              Work session duration (minutes)")
	fmt.Println("  break_duration             Short break duration (minutes)")
	fmt.Println("  long_break_duration        Long break duration (minutes)")
	fmt.Println("  sessions_until_long_break  Number of sessions before long break")
	fmt.Println("  work_message               Message displayed during work sessions")
	fmt.Println("  break_message              Message displayed during break sessions")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  pomodoro config write defaults")
	fmt.Println("  pomodoro config set work_duration 30")
	fmt.Println("  pomodoro config set work_message \"Time to focus!\"")
	fmt.Println()
}

func runCLI() error {
	args := os.Args

	if len(args) < 2 {
		// No arguments, run the TUI
		return nil
	}

	command := args[1]

	switch command {
	case "config":
		return handleConfigCommands(args[1:])
	case "version", "-v", "--version":
		printVersion()
		os.Exit(0)
	case "help", "-h", "--help":
		printUsage()
		os.Exit(0)
	default:
		return fmt.Errorf("unknown command: %s\nRun 'pomodoro help' for usage", command)
	}

	return nil
}
