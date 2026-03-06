package workflow

import (
	"os"
	"strings"
	"sync/atomic"
)

var promptRedactionState atomic.Int32

func init() {
	promptRedactionState.Store(1) // default enabled
}

func setPromptRedactionEnabled(enabled bool) {
	if enabled {
		promptRedactionState.Store(1)
		return
	}
	promptRedactionState.Store(0)
}

func promptRedactionEnabled() bool {
	override := strings.ToLower(strings.TrimSpace(os.Getenv("XGIT_PROMPT_REDACTION")))
	switch override {
	case "on", "true", "1", "yes":
		return true
	case "off", "false", "0", "no":
		return false
	}
	return promptRedactionState.Load() == 1
}
