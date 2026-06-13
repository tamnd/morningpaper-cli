package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) postCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "post <url>",
		Short: "Fetch a single Morning Paper post by URL",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			a.progressf("fetching %s...", args[0])
			post, err := a.client.FetchPost(cmd.Context(), args[0])
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOut(post)
		},
	}
}
