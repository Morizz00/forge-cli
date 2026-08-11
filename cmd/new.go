package cmd

import (
	"fmt"

	"github.com/Morizz00/forge-cli/internal/scaffold"
	"github.com/Morizz00/forge-cli/internal/ui"
	"github.com/spf13/cobra"
)

var newModule string

var newCmd = &cobra.Command{
	Use:   "new <type> <name>",
	Short: "Scaffold a new project from a template",
	Long: `new generates a real, runnable project: a Go HTTP service with a
health endpoint and test, a Dockerfile, an example migration, and a
forge.toml already wired to run it. Known types: api, service, monorepo.`,
	Args: cobra.ExactArgs(2),
	RunE: runNew,
}

func init() {
	newCmd.Flags().StringVar(&newModule, "module", "", "Go module path (defaults to the project name)")
	rootCmd.AddCommand(newCmd)
}

func runNew(cmd *cobra.Command, args []string) error {
	typ, name := args[0], args[1]
	dir, err := scaffold.New(scaffold.Options{
		Type:   typ,
		Name:   name,
		Dir:    projectDir,
		Module: newModule,
	})
	if err != nil {
		return err
	}
	fmt.Println(ui.Ok.Render("created") + ui.Muted.Render("  "+dir))
	fmt.Println("\n  cd " + name)
	fmt.Println("  forge doctor")
	fmt.Println("  forge up")
	return nil
}
