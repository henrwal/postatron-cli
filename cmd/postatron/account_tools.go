package main

import (
	"fmt"
	"strings"
	"text/tabwriter"

	"github.com/henrwal/postatron-cli/apiv1"
	"github.com/spf13/cobra"
)

// Commands that act on one connected account: Pinterest boards, TikTok's
// posting options, moving an account to another profile and disconnecting it.

func newListPinterestBoardsCommand(g *globals) *cobra.Command {
	return &cobra.Command{
		Use:   "list-pinterest-boards <account-id>",
		Short: "List a Pinterest account's boards, with the default board marked",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			list, err := g.ops().ListPinterestBoards(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			if g.asJSON {
				return printJSON(g.out, list)
			}
			tw := tabwriter.NewWriter(g.out, 0, 4, 2, ' ', 0)
			fmt.Fprintln(tw, "ID\tNAME\tPRIVACY\tPINS\tDEFAULT")
			for _, b := range list.Data {
				def := ""
				if b.Default {
					def = "yes"
				}
				fmt.Fprintf(tw, "%s\t%s\t%s\t%d\t%s\n", b.ID, b.Name, strings.ToLower(b.Privacy), b.PinCount, def)
			}
			return tw.Flush()
		},
	}
}

func newCreatePinterestBoardCommand(g *globals) *cobra.Command {
	return &cobra.Command{
		Use:     "create-pinterest-board <account-id> <name>",
		Short:   "Create a public board on a Pinterest account (a name it already has answers with that board)",
		Example: `  postatron create-pinterest-board 1130000000000000000 "Autumn recipes"`,
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			out, err := g.ops().CreatePinterestBoard(cmd.Context(), args[0], apiv1.CreatePinterestBoardRequest{Name: strings.TrimSpace(args[1])})
			if err != nil {
				return err
			}
			if g.asJSON {
				return printJSON(g.out, out)
			}
			fmt.Fprintf(g.out, "Board %s  %q\n", out.Board.ID, out.Board.Name)
			if out.DefaultBoardID == out.Board.ID {
				fmt.Fprintln(g.out, "It is the account's default board.")
			}
			return nil
		},
	}
}

func newSetDefaultPinterestBoardCommand(g *globals) *cobra.Command {
	return &cobra.Command{
		Use:     "set-default-pinterest-board <account-id> <board>",
		Short:   "Choose the board a Pinterest account's posts are saved to when a post names none",
		Example: `  postatron set-default-pinterest-board 1130000000000000000 "Autumn recipes"`,
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			account, err := g.ops().SetDefaultPinterestBoard(cmd.Context(), args[0], apiv1.SetDefaultBoardRequest{Board: strings.TrimSpace(args[1])})
			if err != nil {
				return err
			}
			if g.asJSON {
				return printJSON(g.out, account)
			}
			fmt.Fprintf(g.out, "Default board for %s:%s is now %s.\n", account.Platform, account.Username, account.DefaultBoardID)
			return nil
		},
	}
}

func newGetTikTokCreatorInfoCommand(g *globals) *cobra.Command {
	return &cobra.Command{
		Use:   "get-tiktok-creator-info <account-id>",
		Short: "Show what TikTok lets this creator do right now: privacy levels, interactions turned off, longest video",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			info, err := g.ops().GetTikTokCreatorInfo(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			if g.asJSON {
				return printJSON(g.out, info)
			}
			fmt.Fprintf(g.out, "Posting as:    %s (@%s)\n", info.Nickname, info.Username)
			fmt.Fprintf(g.out, "Privacy:       %s\n", strings.ToLower(strings.Join(info.PrivacyLevelOptions, ", ")))
			var off []string
			if info.CommentDisabled {
				off = append(off, "comments")
			}
			if info.DuetDisabled {
				off = append(off, "duet")
			}
			if info.StitchDisabled {
				off = append(off, "stitch")
			}
			turnedOff := "none"
			if len(off) > 0 {
				turnedOff = strings.Join(off, ", ")
			}
			fmt.Fprintf(g.out, "Turned off:    %s\n", turnedOff)
			fmt.Fprintf(g.out, "Longest video: %d seconds\n", info.MaxVideoDurationSec)
			return nil
		},
	}
}

func newMoveAccountCommand(g *globals) *cobra.Command {
	return &cobra.Command{
		Use:     "move-account <account-id> <profile>",
		Short:   "Move a connected account into another profile (a profile holds one account per platform)",
		Example: `  postatron move-account 1784140000000 "Acme Ltd"`,
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			account, err := g.ops().MoveAccount(cmd.Context(), args[0], apiv1.MoveAccountRequest{Profile: strings.TrimSpace(args[1])})
			if err != nil {
				return err
			}
			if g.asJSON {
				return printJSON(g.out, account)
			}
			fmt.Fprintf(g.out, "Moved %s:%s to profile %s.\n", account.Platform, account.Username, account.ProfileName)
			return nil
		},
	}
}

func newDisconnectAccountCommand(g *globals) *cobra.Command {
	return &cobra.Command{
		Use:   "disconnect-account <account-id>",
		Short: "Disconnect a social account from Postatron (nothing on the platform changes)",
		Long: "Disconnect a social account from Postatron. Nothing on the platform changes, but posts still scheduled to it fail when they come due, " +
			"and connecting it again needs a sign-in (connect-account).",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			out, err := g.ops().DisconnectAccount(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			if g.asJSON {
				return printJSON(g.out, out)
			}
			fmt.Fprintf(g.out, "Disconnected %s.", out.ID)
			if out.Message != "" {
				fmt.Fprintf(g.out, " %s", out.Message)
			}
			fmt.Fprintln(g.out)
			return nil
		},
	}
}
