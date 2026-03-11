package cmd

import "github.com/spf13/cobra"

func NewRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:   "xgit",
		Short: "AI layer on top of git",
		Long:  "xgit is an AI-powered CLI layer that orchestrates git workflows with model adapters.",
	}

	root.PersistentFlags().String("provider", "", "Model provider override for this command (openai|claude|codex-cli|ollama)")
	root.PersistentFlags().String("model", "", "Model override for this command")

	root.AddCommand(
		newConfigCommand(),
		newAliasCommand(),
		newInitCommand(),
		newVersionCommand(),
		newUpdateCommand(),
		newCommitCommand(),
		newAutoCommand(),
		newEnhanceCommand(),
		newReviewCommand(),
		newMergeCommand(),
		newRebaseCommand(),
		newSafeRefactorCommand(),
		newPRSplitCommand(),
		newDeadcodeCommand(),
		newHistDebugCommand(),
		newCompareCommand(),
		newDoGitCommand(),
		newExplainCommand(),
		newWhyCommand(),
		newMapCommand(),
		newTestFixCommand(),
		newDocCommand(),
		newFeatureCommand(),
		newRepoCommand(),
		newSyncCommand(),
		newDoctorCommand(),
	)
	registerAliasShortcuts(root)

	root.SetHelpTemplate(root.HelpTemplate() + "\nExamples:\n  xgit init --wizard\n  xgit init --provider openai --api-key-env OPENAI_API_KEY --non-interactive\n  xgit config show\n  xgit update --check\n  xgit alias set ship \"review --base main\" \"commit --apply\"\n  xgit auto --base main\n  xgit auto --base main --aggressive\n  xgit commit\n  xgit enhance --focus readability\n  xgit safe-refactor --base main --focus structure\n  xgit review --base main\n  xgit compare main HEAD\n  xgit do-git compare my branch with main before I merge\n  xgit merge\n  xgit rebase main --auto-resolve --auto-apply\n  xgit pr-split --base main\n  xgit deadcode --lang go\n  xgit explain commit HEAD~1\n  xgit explain history main..HEAD --limit 40\n  xgit map\n  xgit test-fix\n  xgit doc --write\n  xgit feature stash auth src/auth\n  xgit repo merge ../other-repo vendor/other\n  xgit sync --fix\n  xgit doctor\n")
	root.SilenceUsage = true
	root.SilenceErrors = true

	return root
}
