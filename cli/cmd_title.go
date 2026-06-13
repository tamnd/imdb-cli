package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) titleCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "title <id-or-url>",
		Short: "Show title details (id like tt0111161 or full IMDB URL)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			a.progressf("fetching title %s...", args[0])
			td, err := a.client.TitleByID(cmd.Context(), args[0])
			if err != nil {
				return mapFetchErr(err)
			}
			return a.render(td)
		},
	}
}
