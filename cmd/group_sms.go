package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/1zun4/zte-cpe-go/pkg/g5ts"
	"github.com/spf13/cobra"
)

func newSMSGroupCommand() *cobra.Command {
	group := newGroupCommand("sms", "Read, send and manage SMS")

	list := groupAction("list", "List stored messages, newest first", runSMSList)
	list.Flags().String("folder", "", "Only show this folder (inbox, unread, sent, failed, drafts)")
	list.Flags().String("storage", "device", "Message storage (device or sim)")
	list.Flags().Uint32("limit", 0, "Maximum number of messages")
	list.Flags().Bool("mark-read", false, "Mark listed unread messages as read")
	list.Flags().Bool("json", false, "Output JSON instead of text")
	list.Flags().Bool("pretty", false, "Pretty-print JSON output")
	group.AddCommand(list)

	send := groupWriteAction("send [numbers...]", "Send a message to one or more numbers", cobra.MinimumNArgs(1),
		func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, numbers []string) error {
			message, err := cmd.Flags().GetString("message")
			if err != nil {
				return err
			}
			return client.SendSMS(ctx, numbers, message)
		})
	send.Flags().StringP("message", "m", "", "Message text")
	groupRequired(send, "message")
	group.AddCommand(send)

	settings := groupAction("settings", "Show or change SMS settings", runSMSSettings)
	group.AddCommand(
		groupWriteAction("delete [ids...]", "Delete messages by ID", cobra.MinimumNArgs(1),
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
				ids, err := groupUint64IDs(args)
				if err != nil {
					return err
				}
				return client.DeleteSMS(ctx, ids)
			}),
		groupWriteAction("mark-read [ids...]", "Mark messages as read", cobra.MinimumNArgs(1),
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
				ids, err := groupUint64IDs(args)
				if err != nil {
					return err
				}
				return client.MarkSMSRead(ctx, ids)
			}),
		groupReadAction("capacity", "Show storage usage", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.SMSCapacity(ctx)
		}),
		settings,
	)
	settings.Flags().String("center", "", "SMS service center number")
	settings.Flags().String("validity", "", "Validity (twelve-hours, one-day, one-week, largest)")
	settings.Flags().String("report", "", "Request delivery reports (on or off)")
	return group
}

func runSMSList(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
	flags := cmd.Flags()
	folder, err := flags.GetString("folder")
	if err != nil {
		return err
	}
	if folder != "" {
		if _, err := groupEnum(folder, "inbox", "unread", "sent", "failed", "drafts"); err != nil {
			return err
		}
	}
	storage, err := flags.GetString("storage")
	if err != nil {
		return err
	}
	if _, err := groupEnum(storage, "device", "sim"); err != nil {
		return err
	}
	filter := g5ts.SMSFilter{Storage: g5ts.SMSStorage(storage)}
	switch folder {
	case "unread":
		tag := g5ts.SMSTagUnread
		filter.Tag = &tag
	case "sent":
		tag := g5ts.SMSTagSent
		filter.Tag = &tag
	case "failed":
		tag := g5ts.SMSTagSendFailed
		filter.Tag = &tag
	case "drafts":
		tag := g5ts.SMSTagDraft
		filter.Tag = &tag
	}
	if flags.Changed("limit") {
		limit, err := flags.GetUint32("limit")
		if err != nil {
			return err
		}
		filter.Limit = &limit
	}
	messages, err := client.SMSMessages(ctx, filter)
	if err != nil {
		return err
	}
	if folder == "inbox" {
		inbox := messages[:0]
		for _, message := range messages {
			if message.Tag == g5ts.SMSTagRead || message.Tag == g5ts.SMSTagUnread {
				inbox = append(inbox, message)
			}
		}
		messages = inbox
	}

	jsonOutput, err := flags.GetBool("json")
	if err != nil {
		return err
	}
	pretty, err := flags.GetBool("pretty")
	if err != nil {
		return err
	}
	if jsonOutput || pretty {
		if err := groupPrintJSON(cmd, messages, pretty); err != nil {
			return err
		}
	} else if len(messages) == 0 {
		if _, err := fmt.Fprintln(cmd.OutOrStdout(), "no messages"); err != nil {
			return err
		}
	} else {
		for _, message := range messages {
			timestamp := ""
			if message.Timestamp != nil {
				timestamp = message.Timestamp.Format("2006-01-02 15:04:05 -07:00")
			}
			state := "read"
			direction := "from"
			switch message.Tag {
			case g5ts.SMSTagUnread:
				state = "UNREAD"
			case g5ts.SMSTagSent:
				state, direction = "sent", "to"
			case g5ts.SMSTagSendFailed:
				state, direction = "FAILED", "to"
			case g5ts.SMSTagDraft:
				state, direction = "draft", "to"
			}
			if _, err := fmt.Fprintf(cmd.OutOrStdout(), "#%d [%s] %s %s %s\n%s\n\n", message.ID, state, timestamp, direction, message.Number, message.Content); err != nil {
				return err
			}
		}
	}

	markRead, err := flags.GetBool("mark-read")
	if err != nil {
		return err
	}
	if markRead {
		ids := make([]uint64, 0, len(messages))
		for _, message := range messages {
			if message.Tag == g5ts.SMSTagUnread {
				ids = append(ids, message.ID)
			}
		}
		return client.MarkSMSRead(ctx, ids)
	}
	return nil
}

func runSMSSettings(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
	center, err := groupStringFlag(cmd, "center")
	if err != nil {
		return err
	}
	validityArg, err := groupStringFlag(cmd, "validity")
	if err != nil {
		return err
	}
	report, err := groupOnOffFlag(cmd, "report")
	if err != nil {
		return err
	}
	current, err := client.SMSSettings(ctx)
	if err != nil {
		return err
	}
	if groupNothingChanged(center, validityArg, report) {
		return groupPrintJSON(cmd, current, true)
	}
	if center != nil && *center == "" {
		return fmt.Errorf("service center number must not be empty")
	}
	settings := current
	if center != nil {
		settings.CenterNumber = *center
	}
	if validityArg != nil {
		validity, err := groupEnum(*validityArg, "twelve-hours", "one-day", "one-week", "largest")
		if err != nil {
			return err
		}
		settings.Validity = g5ts.SMSValidity(strings.ReplaceAll(validity, "-", "_"))
	}
	if report != nil {
		settings.DeliveryReport = *report
	}
	if err := client.SetSMSSettings(ctx, settings); err != nil {
		return err
	}
	return groupOK(cmd)
}
