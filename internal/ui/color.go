package ui

import (
	"fmt"
	"os"
	"strings"
)

const (
	ansiReset  = "\033[0m"
	ansiBold   = "\033[1m"
	ansiRed    = "\033[31m"
	ansiGreen  = "\033[32m"
	ansiYellow = "\033[33m"
	ansiBlue   = "\033[34m"
	ansiCyan   = "\033[36m"
	ansiGray   = "\033[90m"
)

func shouldColor(colorMode, noColorEnv, term string, isTTY bool) bool {
	mode := strings.ToLower(strings.TrimSpace(colorMode))
	switch mode {
	case "always", "on", "1", "true", "yes":
		return true
	case "never", "off", "0", "false", "no":
		return false
	}
	if strings.TrimSpace(noColorEnv) != "" {
		return false
	}
	if !isTTY {
		return false
	}
	term = strings.ToLower(strings.TrimSpace(term))
	return term != "" && term != "dumb"
}

func supportsColor(file *os.File) bool {
	if file == nil {
		return false
	}
	fi, err := file.Stat()
	if err != nil {
		return false
	}
	return shouldColor(os.Getenv("XGIT_COLOR"), os.Getenv("NO_COLOR"), os.Getenv("TERM"), fi.Mode()&os.ModeCharDevice != 0)
}

func colorize(file *os.File, code, text string) string {
	if text == "" || !supportsColor(file) {
		return text
	}
	return fmt.Sprintf("%s%s%s", code, text, ansiReset)
}

func Bold(text string) string       { return colorize(os.Stdout, ansiBold, text) }
func Info(text string) string       { return colorize(os.Stdout, ansiCyan, text) }
func Success(text string) string    { return colorize(os.Stdout, ansiGreen, text) }
func Warning(text string) string    { return colorize(os.Stdout, ansiYellow, text) }
func Error(text string) string      { return colorize(os.Stdout, ansiRed, text) }
func Accent(text string) string     { return colorize(os.Stdout, ansiBlue, text) }
func Muted(text string) string      { return colorize(os.Stdout, ansiGray, text) }
func InfoErr(text string) string    { return colorize(os.Stderr, ansiCyan, text) }
func WarningErr(text string) string { return colorize(os.Stderr, ansiYellow, text) }
func ErrorErr(text string) string   { return colorize(os.Stderr, ansiRed, text) }
func AccentErr(text string) string  { return colorize(os.Stderr, ansiBlue, text) }
