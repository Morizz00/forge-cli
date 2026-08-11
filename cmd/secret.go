package cmd

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/Morizz00/forge-cli/internal/secret"
	"github.com/Morizz00/forge-cli/internal/ui"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var secretCmd = &cobra.Command{
	Use:   "secret",
	Short: "Manage local secrets",
}

var secretSetCmd = &cobra.Command{
	Use:   "set <key>",
	Short: "Set a secret",
	Args:  cobra.ExactArgs(1),
	RunE:  runSecretSet,
}

var secretListCmd = &cobra.Command{
	Use:   "list",
	Short: "List secret keys",
	RunE:  runSecretList,
}

var secretRemoveCmd = &cobra.Command{
	Use:   "remove <key>",
	Short: "Remove a secret",
	Args:  cobra.ExactArgs(1),
	RunE:  runSecretRemove,
}

func init() {
	secretCmd.AddCommand(secretSetCmd, secretListCmd, secretRemoveCmd)
	rootCmd.AddCommand(secretCmd)
}

func runSecretSet(cmd *cobra.Command, args []string) error {
	key := args[0]
	value, err := promptSecretValue(key)
	if err != nil {
		return err
	}
	if value == "" {
		return fmt.Errorf("empty value — nothing saved")
	}
	if err := secret.Set(projectDir, key, value); err != nil {
		return err
	}
	fmt.Println(ui.Ok.Render("saved") + ui.Muted.Render("  "+key))
	return nil
}

func runSecretList(cmd *cobra.Command, args []string) error {
	s, err := secret.Load(projectDir)
	if err != nil {
		return err
	}
	if len(s.Values) == 0 {
		fmt.Println(ui.Muted.Render("no secrets set"))
		return nil
	}
	for _, k := range sortedStringKeys(s.Values) {
		fmt.Println(ui.Row(k, 24, ui.Muted.Render("set")))
	}
	return nil
}

func runSecretRemove(cmd *cobra.Command, args []string) error {
	key := args[0]
	removed, err := secret.Remove(projectDir, key)
	if err != nil {
		return err
	}
	if !removed {
		fmt.Println(ui.Muted.Render("no such secret: " + key))
		return nil
	}
	fmt.Println(ui.Ok.Render("removed") + ui.Muted.Render("  "+key))
	return nil
}

// promptSecretValue reads a value without echoing it to the terminal, so
// it never lands in shell history or a visible terminal buffer. Falls
// back to a plain line read when stdin isn't a terminal (e.g. piped).
func promptSecretValue(key string) (string, error) {
	fmt.Printf("value for %s: ", key)
	if term.IsTerminal(int(os.Stdin.Fd())) {
		b, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Println()
		if err != nil {
			return "", err
		}
		return string(b), nil
	}
	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

func sortedStringKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
