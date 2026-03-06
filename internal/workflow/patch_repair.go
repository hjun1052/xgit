package workflow

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/hjun1052/xgit/internal/gitutil"
	"github.com/hjun1052/xgit/internal/model"
	"github.com/hjun1052/xgit/internal/patch"
	"github.com/hjun1052/xgit/internal/prompt"
)

const defaultMaxPatchBytes = 512 * 1024

func preparePatchForApply(ctx context.Context, provider model.Provider, rawOutput string, fallbackFiles []string) (patchText string, repaired bool, err error) {
	patchText = patch.PrepareUnifiedDiff(rawOutput, fallbackFiles)
	if strings.TrimSpace(patchText) == "" {
		return "", false, nil
	}
	if err := validatePatchSize(patchText); err != nil {
		return "", false, err
	}

	checkErr := gitutil.ApplyPatchCheck(patchText)
	if checkErr == nil {
		return patchText, false, nil
	}
	if provider == nil {
		return "", false, fmt.Errorf("suggested patch failed check: %w", checkErr)
	}

	system, user := prompt.PatchRepairPrompt(rawOutput, checkErr.Error(), fallbackFiles)
	resp, repairErr := generateWithRetry(ctx, provider, model.Request{
		Task:         "patch-repair",
		SystemPrompt: system,
		UserPrompt:   user,
	})
	if repairErr != nil {
		return "", false, fmt.Errorf("suggested patch failed check: %v (repair failed: %w)", checkErr, repairErr)
	}

	repairedPatch := patch.PrepareUnifiedDiff(resp.Text, fallbackFiles)
	if strings.TrimSpace(repairedPatch) == "" {
		return "", false, fmt.Errorf("suggested patch failed check: %v (repair did not return unified diff)", checkErr)
	}
	if err := validatePatchSize(repairedPatch); err != nil {
		return "", false, fmt.Errorf("suggested patch failed check: %v (repaired patch rejected: %w)", checkErr, err)
	}
	if err := gitutil.ApplyPatchCheck(repairedPatch); err != nil {
		return "", false, fmt.Errorf("suggested patch failed check: %v (repaired patch also failed: %w)", checkErr, err)
	}
	return repairedPatch, true, nil
}

func validatePatchSize(patchText string) error {
	maxBytes := maxPatchBytes()
	if maxBytes <= 0 {
		return nil
	}
	if len(patchText) > maxBytes {
		return fmt.Errorf("patch too large (%d bytes > limit %d); split the change or increase XGIT_MAX_PATCH_BYTES", len(patchText), maxBytes)
	}
	return nil
}

func maxPatchBytes() int {
	raw := strings.TrimSpace(os.Getenv("XGIT_MAX_PATCH_BYTES"))
	if raw == "" {
		return defaultMaxPatchBytes
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		return defaultMaxPatchBytes
	}
	return v
}
