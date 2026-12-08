package main

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/henrwal/postatron-cli/apiv1"
	"github.com/spf13/cobra"
)

// Comment-to-DM automations: when someone comments a keyword on a post of an
// Instagram account or Facebook Page, Postatron sends them the reply by
// private message, once per comment.

func newListAutomationsCommand(g *globals) *cobra.Command {
	return &cobra.Command{
		Use:   "list-automations",
		Short: "List comment-to-DM automations, with how many comments matched and DMs went out",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			list, err := g.ops().ListAutomations(cmd.Context())
			if err != nil {
				return err
			}
			if g.asJSON {
				return printJSON(g.out, list)
			}
			tw := tabwriter.NewWriter(g.out, 0, 4, 2, ' ', 0)
			fmt.Fprintln(tw, "ID\tACCOUNT\tPLATFORM\tKEYWORDS\tSTATE\tMATCHED\tSENT")
			for _, a := range list.Data {
				fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%d\t%d\n", a.ID, a.AccountID, a.Platform, strings.Join(a.Keywords, ", "), automationState(a), a.Matched, a.Sent)
			}
			if err := tw.Flush(); err != nil {
				return err
			}
			fmt.Fprintf(g.out, "%d of %d automations on your plan.\n", len(list.Data), list.Limit)
			return nil
		},
	}
}

func automationState(a apiv1.Automation) string {
	if a.Enabled {
		return "on"
	}
	return "off"
}

// automationSkips says which comments it leaves unanswered.
func automationSkips(a apiv1.Automation) string {
	var parts []string
	if len(a.ExcludeWords) > 0 {
		parts = append(parts, "comments containing "+strings.Join(a.ExcludeWords, ", "))
	}
	if a.SkipProfanity {
		parts = append(parts, "swearing and slurs")
	}
	if len(parts) == 0 {
		return "nothing"
	}
	return strings.Join(parts, "; ")
}

func printAutomation(w io.Writer, a apiv1.Automation) {
	fmt.Fprintf(w, "Automation %s  [%s]\n", a.ID, automationState(a))
	fmt.Fprintf(w, "Account:   %s (%s)\n", a.AccountID, a.Platform)
	fmt.Fprintf(w, "Keywords:  %s\n", strings.Join(a.Keywords, ", "))
	fmt.Fprintf(w, "Skips:     %s\n", automationSkips(a))
	fmt.Fprintf(w, "Reply:     %s\n", oneLine(a.Reply))
	fmt.Fprintf(w, "Matched:   %d comments, %d DMs sent\n", a.Matched, a.Sent)
	if a.LastError != "" {
		fmt.Fprintf(w, "Last error: %s\n", a.LastError)
	}
}

func newCreateAutomationCommand(g *globals) *cobra.Command {
	var (
		req        apiv1.CreateAutomationRequest
		allowSwear bool
	)
	cmd := &cobra.Command{
		Use:   "create-automation",
		Short: "Send a private reply to everyone who comments a keyword on an Instagram account's or Facebook Page's posts",
		Long: "Create a comment-to-DM automation. From now on, anyone who comments one of the keywords on the account's posts is sent the reply by private message, once per comment. " +
			"Comments with swearing or slurs, or any of --exclude-words, get no DM even with a keyword in them; --allow-profanity answers swearing too. " +
			"It sends real messages to real people. Starter includes 3, Growth 10 and Scale 25, paused ones counted.",
		Example: `  postatron create-automation --account-id 1784140000000 --keywords PRICE,link --reply "Here's the link: https://example.com/shop" --exclude-words scam,refund`,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			req.AccountID = strings.TrimSpace(req.AccountID)
			if allowSwear {
				// Left out, the server skips swearing, as the dashboard does.
				skip := false
				req.SkipProfanity = &skip
			}
			a, err := g.ops().CreateAutomation(cmd.Context(), req)
			if err != nil {
				return err
			}
			if g.asJSON {
				return printJSON(g.out, a)
			}
			printAutomation(g.out, *a)
			return nil
		},
	}
	cmd.Flags().StringVar(&req.AccountID, "account-id", "", "the Instagram account or Facebook Page to watch, from list-accounts (required)")
	cmd.Flags().StringSliceVar(&req.Keywords, "keywords", nil, "1 to 10 keywords, each up to 80 characters, matched anywhere in a comment, ignoring case (required)")
	cmd.Flags().StringVar(&req.Reply, "reply", "", "the private message to send, up to 900 characters (required)")
	cmd.Flags().StringSliceVar(&req.ExcludeWords, "exclude-words", nil, "up to 50 words or phrases; a comment containing any of them gets no DM")
	cmd.Flags().BoolVar(&allowSwear, "allow-profanity", false, "answer comments with swearing or slurs too (skipped by default)")
	cmd.Flags().BoolVar(&req.Paused, "paused", false, "create it switched off")
	_ = cmd.MarkFlagRequired("account-id")
	_ = cmd.MarkFlagRequired("keywords")
	_ = cmd.MarkFlagRequired("reply")
	return cmd
}

func newUpdateAutomationCommand(g *globals) *cobra.Command {
	var (
		keywords        []string
		reply           string
		enable, disable bool
		excludeWords    []string
		skipProfanity   bool
	)
	cmd := &cobra.Command{
		Use:   "update-automation <id>",
		Short: "Change an automation's keywords, reply or what it skips, or switch it on or off",
		Example: `  postatron update-automation fn_123 --reply "New link: https://example.com/sale"
  postatron update-automation fn_123 --exclude-words scam,refund --skip-profanity
  postatron update-automation fn_123 --disable`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if enable && disable {
				return usageError("--enable and --disable cannot be used together")
			}
			var req apiv1.UpdateAutomationRequest
			if cmd.Flags().Changed("keywords") {
				req.Keywords = keywords
			}
			if cmd.Flags().Changed("reply") {
				req.Reply = &reply
			}
			if enable || disable {
				on := enable
				req.Enabled = &on
			}
			if cmd.Flags().Changed("exclude-words") {
				words := excludeWords
				if words == nil {
					words = []string{}
				}
				req.ExcludeWords = &words
			}
			if cmd.Flags().Changed("skip-profanity") {
				req.SkipProfanity = &skipProfanity
			}
			if req.Keywords == nil && req.Reply == nil && req.Enabled == nil && req.ExcludeWords == nil && req.SkipProfanity == nil {
				return usageError("nothing to change: pass --keywords, --reply, --exclude-words, --skip-profanity, --enable or --disable")
			}
			a, err := g.ops().UpdateAutomation(cmd.Context(), args[0], req)
			if err != nil {
				return err
			}
			if g.asJSON {
				return printJSON(g.out, a)
			}
			printAutomation(g.out, *a)
			return nil
		},
	}
	cmd.Flags().StringSliceVar(&keywords, "keywords", nil, "replace the keywords: 1 to 10, each up to 80 characters")
	cmd.Flags().StringVar(&reply, "reply", "", "replace the private message, up to 900 characters")
	cmd.Flags().StringSliceVar(&excludeWords, "exclude-words", nil, `replace the excluded words, up to 50; --exclude-words "" removes them all`)
	cmd.Flags().BoolVar(&skipProfanity, "skip-profanity", false, "--skip-profanity skips comments with swearing or slurs, --skip-profanity=false answers them")
	cmd.Flags().BoolVar(&enable, "enable", false, "switch it on")
	cmd.Flags().BoolVar(&disable, "disable", false, "switch it off")
	return cmd
}

func newDeleteAutomationCommand(g *globals) *cobra.Command {
	return &cobra.Command{
		Use:   "delete-automation <id>",
		Short: "Delete an automation (DMs it already sent stay sent)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			out, err := g.ops().DeleteAutomation(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			if g.asJSON {
				return printJSON(g.out, out)
			}
			fmt.Fprintf(g.out, "Deleted automation %s. It no longer answers comments.\n", out.ID)
			return nil
		},
	}
}
