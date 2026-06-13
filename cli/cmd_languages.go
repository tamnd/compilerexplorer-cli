package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) languagesCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "languages",
		Short: "List all supported programming languages",
		Long:  "Fetch and list all programming languages supported by Compiler Explorer.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			a.progressf("fetching languages...")
			langs, err := a.client.Languages(cmd.Context())
			if err != nil {
				return mapFetchErr(err)
			}
			if a.limit > 0 && a.limit < len(langs) {
				langs = langs[:a.limit]
			}
			return a.renderOrEmpty(langs, len(langs))
		},
	}
}
