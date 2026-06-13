package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) compilersCmd() *cobra.Command {
	var lang string

	cmd := &cobra.Command{
		Use:   "compilers",
		Short: "List compilers, optionally filtered by language",
		Long: `List compilers available on Compiler Explorer.

Without --lang, lists all compilers across every language.
With --lang <id>, lists only compilers for that language.

Language ids can be found with: ce languages`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if lang != "" {
				a.progressf("fetching compilers for language %q...", lang)
			} else {
				a.progressf("fetching all compilers...")
			}
			compilers, err := a.client.Compilers(cmd.Context(), lang)
			if err != nil {
				return mapFetchErr(err)
			}
			if a.limit > 0 && a.limit < len(compilers) {
				compilers = compilers[:a.limit]
			}
			return a.renderOrEmpty(compilers, len(compilers))
		},
	}

	cmd.Flags().StringVar(&lang, "lang", "", "filter compilers to this language id (e.g. c++, rust, go)")
	return cmd
}

func (a *App) compilerCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "compiler <id>",
		Short: "Show details for a specific compiler",
		Long: `Show details for the compiler with the given id.

Compiler ids can be found with: ce compilers`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id := args[0]
			a.progressf("fetching compiler %q...", id)
			comp, err := a.client.GetCompiler(cmd.Context(), id)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.render(comp)
		},
	}
}
