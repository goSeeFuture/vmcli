package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/user/vmcli/pkg/vm"
)

var validProperties = []string{"disk"}

var sizeUnits = []string{"K", "KB", "M", "MB", "G", "GB", "T", "TB"}

func init() {
	rootCmd.AddCommand(completionCmd)

	rootCmd.RegisterFlagCompletionFunc("help", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		return nil, cobra.ShellCompDirectiveNoFileComp
	})
}

var completionCmd = &cobra.Command{
	Use:   "completion [bash|zsh|fish]",
	Short: "Generate shell completion scripts",
	Long: `Generate shell completion scripts for vmcli.

To load completions:

Bash:
  $ source <(vmcli completion bash)

  # To load completions for each session, execute once:
  # Linux:
  $ vmcli completion bash > /etc/bash_completion.d/vmcli
  # macOS:
  $ vmcli completion bash > /usr/local/etc/bash_completion.d/vmcli

Zsh:
  # If shell completion is not already enabled in your environment,
  # you will need to enable it.  You can execute the following once:
  $ echo "autoload -U compinit; compinit" >> ~/.zshrc

  # To load completions for each session, execute once:
  $ vmcli completion zsh > "${fpath[1]}/_vmcli"

  # You will need to start a new shell for this setup to take effect.

Fish:
  $ vmcli completion fish | source

  # To load completions for each session, execute once:
  $ vmcli completion fish > ~/.config/fish/completions/vmcli.fish
`,
	DisableFlagsInUseLine: true,
	ValidArgs:             []string{"bash", "zsh", "fish"},
	Args:                  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		switch args[0] {
		case "bash":
			cmd.Root().GenBashCompletion(os.Stdout)
		case "zsh":
			cmd.Root().GenZshCompletion(os.Stdout)
		case "fish":
			cmd.Root().GenFishCompletion(os.Stdout, true)
		}
	},
}

func completeInstanceNames(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	instances, err := vm.ListInstances()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var names []string
	for _, inst := range instances {
		if strings.HasPrefix(inst.Name, toComplete) {
			names = append(names, inst.Name)
		}
	}

	return names, cobra.ShellCompDirectiveNoFileComp
}

func completeProperties(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	var names []string
	for _, prop := range validProperties {
		if strings.HasPrefix(prop, toComplete) {
			names = append(names, prop)
		}
	}
	return names, cobra.ShellCompDirectiveNoFileComp
}

func completeDiskSizes(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	var suggestions []string

	baseSizes := []string{"1", "2", "4", "5", "8", "10", "16", "20", "32", "40", "50", "64", "80", "100", "128", "256", "512", "1024"}

	for _, base := range baseSizes {
		for _, unit := range sizeUnits {
			suggestion := base + unit
			if strings.HasPrefix(suggestion, toComplete) {
				suggestions = append(suggestions, suggestion)
			}
		}
	}

	return suggestions, cobra.ShellCompDirectiveNoFileComp
}

func completeCommands(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) == 0 {
		var commands []string
		for _, c := range rootCmd.Commands() {
			if c.Name() != "completion" && c.Name() != "help" && strings.HasPrefix(c.Name(), toComplete) {
				commands = append(commands, c.Name())
			}
		}
		return commands, cobra.ShellCompDirectiveNoFileComp
	}
	return nil, cobra.ShellCompDirectiveNoFileComp
}

func getImageNames() []string {
	return []string{
		"ubuntu:20.04",
		"ubuntu:22.04",
		"ubuntu:24.04",
		"ubuntu:latest",
		"debian:10",
		"debian:11",
		"debian:12",
		"debian:latest",
		"centos:7",
		"centos:8",
		"centos:9",
		"centos:latest",
		"fedora:38",
		"fedora:39",
		"fedora:latest",
	}
}

func completeImages(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	var images []string
	for _, img := range getImageNames() {
		if strings.HasPrefix(img, toComplete) {
			images = append(images, img)
		}
	}
	return images, cobra.ShellCompDirectiveNoFileComp
}

func getHistoryFiles() []string {
	historyDir, err := getConfigDir()
	if err != nil {
		return nil
	}
	historyPath := filepath.Join(historyDir, "history")
	files, _ := filepath.Glob(filepath.Join(historyPath, "*.json"))
	return files
}

func getConfigDir() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(homeDir, ".local", "share", "vmcli"), nil
}
