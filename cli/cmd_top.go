package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) chartCmd(name, short string, defaultLimit int) *cobra.Command {
	return &cobra.Command{
		Use:   name,
		Short: short,
		RunE: func(cmd *cobra.Command, _ []string) error {
			n := a.effectiveLimit(defaultLimit)
			a.progressf("fetching %s...", name)
			titles, err := a.client.Chart(cmd.Context(), name, n)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(titles, len(titles))
		},
	}
}
