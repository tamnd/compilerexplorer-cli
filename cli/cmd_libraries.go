package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) librariesCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "libraries <lang>",
		Short: "List available libraries for a language",
		Long: `List libraries available for a given language on Compiler Explorer.

The <lang> argument is a language id (e.g. c++, rust, go).
Language ids can be found with: ce languages`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			lang := args[0]
			a.progressf("fetching libraries for language %q...", lang)
			libs, err := a.client.Libraries(cmd.Context(), lang)
			if err != nil {
				return mapFetchErr(err)
			}
			if a.limit > 0 && a.limit < len(libs) {
				libs = libs[:a.limit]
			}
			return a.renderOrEmpty(libs, len(libs))
		},
	}
}
