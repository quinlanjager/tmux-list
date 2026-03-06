package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"time"

	"golang.org/x/term"
)

const intervalSeconds = 2

func write(text string) {
	os.Stdout.WriteString(text)
}

func clearScreen() {
	write("\x1b[2J\x1b[H")
}

func cleanup(oldState *term.State) {
	write("\x1b[?25h\n")
	if oldState != nil {
		term.Restore(int(os.Stdin.Fd()), oldState)
	}
}

func getTmuxList() string {
	cmd := exec.Command("tmux", "ls")
	out, err := cmd.CombinedOutput()
	if err != nil {
		result := strings.TrimSpace(string(out))
		if result == "" {
			return "No tmux sessions found."
		}
		return result
	}
	return strings.TrimSpace(string(out))
}

func main() {
	var oldState *term.State
	fd := int(os.Stdin.Fd())
	if term.IsTerminal(fd) {
		var err error
		oldState, err = term.MakeRaw(fd)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to set raw mode: %v\n", err)
			os.Exit(1)
		}
	}

	write("\x1b[?25l")

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt)

	// Listen for ESC key in background
	keyCh := make(chan struct{})
	go func() {
		buf := make([]byte, 1)
		for {
			n, err := os.Stdin.Read(buf)
			if err != nil || (n > 0 && (buf[0] == 0x1b || buf[0] == 0x03)) {
				close(keyCh)
				return
			}
		}
	}()

	exit := func() {
		cleanup(oldState)
		os.Exit(0)
	}

	ticker := time.NewTicker(intervalSeconds * time.Second)
	defer ticker.Stop()

	// Initial render
	output := getTmuxList()
	clearScreen()
	write(fmt.Sprintf("tmux sessions (every %ds):\r\n\r\n%s\r\n", intervalSeconds, strings.ReplaceAll(output, "\n", "\r\n")))

	for {
		select {
		case <-sigCh:
			exit()
		case <-keyCh:
			exit()
		case <-ticker.C:
			output := getTmuxList()
			clearScreen()
			write(fmt.Sprintf("tmux sessions (every %ds):\r\n\r\n%s\r\n", intervalSeconds, strings.ReplaceAll(output, "\n", "\r\n")))
		}
	}
}
