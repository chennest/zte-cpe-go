package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/1zun4/zte-cpe-go/pkg/g5ts"
	"github.com/spf13/cobra"
)

func newSIMGroupCommand() *cobra.Command {
	group := newGroupCommand("sim", "SIM card info, PIN/PUK and SIM lock")
	group.AddCommand(
		groupReadAction("info", "Show SIM status, ICCID, IMSI, phone number and PIN/PUK attempts", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			info, err := client.SimInfo(ctx)
			if err != nil {
				return nil, err
			}
			data, err := json.Marshal(info)
			if err != nil {
				return nil, err
			}
			var output map[string]any
			if err := json.Unmarshal(data, &output); err != nil {
				return nil, err
			}
			if spn, ok := info.SPN(); ok {
				output["spn"] = spn
			}
			return output, nil
		}),
		groupReadAction("device-info", "Show modem identity (IMEI, model, versions)", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.ModemDeviceInfo(ctx)
		}),
		groupWriteAction("pin [pin]", "Unlock the SIM with its PIN", cobra.ExactArgs(1),
			func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, args []string) error {
				result := client.EnterSIMPIN(ctx, args[0])
				if err := groupSIMPrintAttempts(ctx, client, cmd); err != nil {
					return err
				}
				return result
			}),
		groupWriteAction("puk [puk] [new-pin]", "Unblock the SIM with PUK and set a new PIN", cobra.ExactArgs(2),
			func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, args []string) error {
				result := client.EnterSIMPUK(ctx, args[0], args[1])
				if err := groupSIMPrintAttempts(ctx, client, cmd); err != nil {
					return err
				}
				return result
			}),
		groupWriteAction("change-pin [old-pin] [new-pin]", "Change the PIN", cobra.ExactArgs(2),
			func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, args []string) error {
				result := client.ChangeSIMPIN(ctx, args[0], args[1])
				if err := groupSIMPrintAttempts(ctx, client, cmd); err != nil {
					return err
				}
				return result
			}),
		groupWriteAction("pin-lock [state] [pin]", "Enable or disable the PIN request", cobra.ExactArgs(2),
			func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, args []string) error {
				required, err := groupOnOffArg(args[0])
				if err != nil {
					return err
				}
				result := client.SetSIMPINRequired(ctx, required, args[1])
				if err := groupSIMPrintAttempts(ctx, client, cmd); err != nil {
					return err
				}
				return result
			}),
		groupReadAction("simlock-trials", "Show remaining network unlock attempts", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.SIMLockTrials(ctx)
		}),
		groupWriteAction("unlock [nck]", "Remove the network lock with the unlock code", cobra.ExactArgs(1),
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
				return client.UnlockSIMLock(ctx, args[0])
			}),
	)
	return group
}

func groupSIMPrintAttempts(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command) error {
	info, err := client.SimInfo(ctx)
	if err != nil {
		return err
	}
	state := "?"
	if info.ModemMainState != nil {
		state = *info.ModemMainState
	}
	pin, puk := "?", "?"
	if info.PINNumber != nil {
		pin = strconv.FormatInt(*info.PINNumber, 10)
	}
	if info.PUKNumber != nil {
		puk = strconv.FormatInt(*info.PUKNumber, 10)
	}
	_, err = fmt.Fprintf(cmd.ErrOrStderr(), "state: %s, PIN attempts left: %s, PUK attempts left: %s\n", state, pin, puk)
	return err
}
