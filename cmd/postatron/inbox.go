package main

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/henrwal/postatron-cli/apiv1"
	"github.com/spf13/cobra"
)

// The inbox reads comments and direct messages live from the platforms that
// allow it, and answers them as the account.

func newListInboxPostsCommand(g *globals) *cobra.Command {
	var query apiv1.InboxPostsQuery
	cmd := &cobra.Command{
		Use:   "list-inbox-posts",
		Short: "List recent posts on your accounts with their comment counts (Instagram, Facebook, Threads, Bluesky)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			list, err := g.ops().ListInboxPosts(cmd.Context(), query)
			if err != nil {
				return err
			}
			if g.asJSON {
				return printJSON(g.out, list)
			}
			tw := tabwriter.NewWriter(g.out, 0, 4, 2, ' ', 0)
			fmt.Fprintln(tw, "POST ID\tACCOUNT\tPLATFORM\tCOMMENTS\tPUBLISHED\tTEXT")
			for _, p := range list.Data {
				fmt.Fprintf(tw, "%s\t%s\t%s\t%d\t%s\t%s\n", p.ID, p.AccountID, p.Platform, p.Comments, p.PublishedAt.UTC().Format("2006-01-02"), truncate(oneLine(p.Text), 50))
			}
			if err := tw.Flush(); err != nil {
				return err
			}
			printUnread(g.out, list.Accounts)
			return nil
		},
	}
	cmd.Flags().StringVar(&query.AccountID, "account-id", "", "only this account, from list-accounts")
	cmd.Flags().StringVar(&query.Platform, "platform", "", "only this platform, e.g. instagram")
	cmd.Flags().StringVar(&query.Range, "range", "", "7d, 30d (default) or 90d")
	return cmd
}

// printUnread names the accounts whose comments or messages could not be
// read, and why.
func printUnread(w io.Writer, accounts []apiv1.InboxAccount) {
	for _, a := range accounts {
		why := a.Error
		if !a.Supported {
			why = a.Reason
		}
		if why == "" {
			continue
		}
		fmt.Fprintf(w, "Not read: %s:%s (%s): %s\n", a.Platform, a.Username, a.AccountID, why)
	}
}

func newListCommentsCommand(g *globals) *cobra.Command {
	var accountID string
	cmd := &cobra.Command{
		Use:     "list-comments <post-id>",
		Short:   "Read the comments on one post, with their replies",
		Example: `  postatron list-comments 17890000000000000 --account-id 1784140000000`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			list, err := g.ops().ListComments(cmd.Context(), strings.TrimSpace(accountID), args[0])
			if err != nil {
				return err
			}
			if g.asJSON {
				return printJSON(g.out, list)
			}
			if len(list.Data) == 0 {
				fmt.Fprintln(g.out, "No comments.")
				return nil
			}
			for _, c := range list.Data {
				printComment(g.out, c, "")
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&accountID, "account-id", "", "the account the post is on, from list-inbox-posts (required)")
	_ = cmd.MarkFlagRequired("account-id")
	return cmd
}

func printComment(w io.Writer, c apiv1.Comment, indent string) {
	who := "@" + c.Author.Username
	if c.Author.Username == "" {
		who = c.Author.Name
	}
	if c.IsOwn {
		who += " (you)"
	}
	fmt.Fprintf(w, "%s%s  %s  %s\n", indent, c.ID, who, c.CreatedAt.UTC().Format(time.RFC3339))
	fmt.Fprintf(w, "%s  %s\n", indent, oneLine(c.Text))
	for _, reply := range c.Replies {
		printComment(w, reply, indent+"    ")
	}
}

func newReplyToCommentCommand(g *globals) *cobra.Command {
	var req apiv1.ReplyToCommentRequest
	cmd := &cobra.Command{
		Use:   "reply-to-comment <post-id>",
		Short: "Reply publicly to a comment, or comment on the post, as the account",
		Long:  "Reply publicly to a comment (--parent-id), or comment on the post, as the account. It is published at once for everyone to see. Works on Instagram, Facebook, Threads and Bluesky.",
		Example: `  postatron reply-to-comment 17890000000000000 --account-id 1784140000000 --parent-id 17900000000000000 --text "Thanks, it's £20"
  postatron reply-to-comment 17890000000000000 --account-id 1784140000000 --text "Link in bio"`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			req.PostID = args[0]
			req.AccountID = strings.TrimSpace(req.AccountID)
			req.ParentID = strings.TrimSpace(req.ParentID)
			c, err := g.ops().ReplyToComment(cmd.Context(), req)
			if err != nil {
				return err
			}
			if g.asJSON {
				return printJSON(g.out, c)
			}
			fmt.Fprintf(g.out, "Posted %s: %s\n", c.ID, oneLine(c.Text))
			return nil
		},
	}
	cmd.Flags().StringVar(&req.AccountID, "account-id", "", "the account the post is on (required)")
	cmd.Flags().StringVar(&req.ParentID, "parent-id", "", "the comment being answered, from list-comments; left out, a new comment on the post")
	cmd.Flags().StringVar(&req.Text, "text", "", "the reply (required)")
	_ = cmd.MarkFlagRequired("account-id")
	_ = cmd.MarkFlagRequired("text")
	return cmd
}

func newListConversationsCommand(g *globals) *cobra.Command {
	var query apiv1.InboxQuery
	cmd := &cobra.Command{
		Use:   "list-conversations",
		Short: "List direct-message conversations, newest first (Instagram, Facebook Pages, Bluesky)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			list, err := g.ops().ListConversations(cmd.Context(), query)
			if err != nil {
				return err
			}
			if g.asJSON {
				return printJSON(g.out, list)
			}
			tw := tabwriter.NewWriter(g.out, 0, 4, 2, ' ', 0)
			fmt.Fprintln(tw, "CONVERSATION ID\tACCOUNT\tPLATFORM\tWITH\tUNREAD\tLAST MESSAGE")
			for _, c := range list.Data {
				fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%d\t%s\n", c.ID, c.AccountID, c.Platform, personName(c.Participant), c.Unread, truncate(oneLine(c.LastMessage), 50))
			}
			if err := tw.Flush(); err != nil {
				return err
			}
			printUnread(g.out, list.Accounts)
			return nil
		},
	}
	cmd.Flags().StringVar(&query.AccountID, "account-id", "", "only this account, from list-accounts")
	cmd.Flags().StringVar(&query.Platform, "platform", "", "only this platform, e.g. instagram")
	return cmd
}

func personName(p apiv1.InboxPerson) string {
	if p.Username != "" {
		return "@" + p.Username
	}
	return p.Name
}

func newListMessagesCommand(g *globals) *cobra.Command {
	var accountID string
	cmd := &cobra.Command{
		Use:     "list-messages <conversation-id>",
		Short:   "Read the messages in one conversation, oldest first",
		Example: `  postatron list-messages t_123 --account-id 1784140000000`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			list, err := g.ops().ListMessages(cmd.Context(), strings.TrimSpace(accountID), args[0])
			if err != nil {
				return err
			}
			if g.asJSON {
				return printJSON(g.out, list)
			}
			if len(list.Data) == 0 {
				fmt.Fprintln(g.out, "No messages.")
				return nil
			}
			for _, m := range list.Data {
				from := "them"
				switch {
				case m.Notice:
					from = "notice"
				case m.Automated:
					from = "you (automation)"
				case m.FromMe:
					from = "you"
				}
				fmt.Fprintf(g.out, "%s  %s: %s\n", m.SentAt.UTC().Format(time.RFC3339), from, oneLine(m.Text))
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&accountID, "account-id", "", "the account, from list-conversations (required)")
	_ = cmd.MarkFlagRequired("account-id")
	return cmd
}

func newSendMessageCommand(g *globals) *cobra.Command {
	var req apiv1.SendMessageRequest
	cmd := &cobra.Command{
		Use:   "send-message <conversation-id>",
		Short: "Reply in a direct-message conversation as the account",
		Long: "Reply in a direct-message conversation as the account. It is delivered at once. " +
			"Instagram and Facebook let a business reply only within 24 hours of the other person's last message.",
		Example: `  postatron send-message t_123 --account-id 1784140000000 --text "Thanks, it's on its way"`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			req.ConversationID = args[0]
			req.AccountID = strings.TrimSpace(req.AccountID)
			req.RecipientID = strings.TrimSpace(req.RecipientID)
			m, err := g.ops().SendMessage(cmd.Context(), req)
			if err != nil {
				return err
			}
			if g.asJSON {
				return printJSON(g.out, m)
			}
			fmt.Fprintf(g.out, "Sent %s: %s\n", m.ID, oneLine(m.Text))
			return nil
		},
	}
	cmd.Flags().StringVar(&req.AccountID, "account-id", "", "the account, from list-conversations (required)")
	cmd.Flags().StringVar(&req.RecipientID, "recipient-id", "", "the other person's id (participant.id), when the platform needs it named")
	cmd.Flags().StringVar(&req.Text, "text", "", "the message (required)")
	_ = cmd.MarkFlagRequired("account-id")
	_ = cmd.MarkFlagRequired("text")
	return cmd
}
