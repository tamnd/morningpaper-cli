package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) tagsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "tags",
		Short: "List the most common tags from recent Morning Paper posts",
		RunE: func(cmd *cobra.Command, _ []string) error {
			n := a.effectiveLimit(20)
			a.progressf("fetching tags...")
			tags, err := a.client.Tags(cmd.Context(), n)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(tags, len(tags))
		},
	}
}
