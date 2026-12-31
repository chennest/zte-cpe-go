package cmd

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/1zun4/zte-cpe-go/pkg/g5ts"
	"github.com/1zun4/zte-cpe-go/pkg/router"
	"github.com/spf13/cobra"
)

func newNetworkGroupCommand() *cobra.Command {
	group := newGroupCommand("network", "Mobile network: signal, selection, locks and antennas")

	setMode := groupWriteAction("set-mode [mode]", "Set network mode (auto, lte-nr, nsa, sa, lte, gsm, wcdma)", cobra.ExactArgs(1),
		func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
			mode, err := groupNetworkSelection(args[0])
			if err != nil {
				return err
			}
			return client.SetNetworkSelection(ctx, mode)
		})
	setMode.RunE = networkClientAction(setMode.RunE, func(ctx context.Context, client router.RouterClient, args []string) error {
		preference, err := groupNetworkBearer(args[0])
		if err != nil {
			return err
		}
		return client.SetNetworkBearerPreference(ctx, preference)
	})

	lockLTE := groupWriteAction("lock-lte [bands]", "Restrict LTE bands (comma separated, or all)", cobra.ExactArgs(1),
		func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
			bands, err := groupParseBands(args[0], g5ts.LTEBands[:])
			if err != nil {
				return err
			}
			return client.SetLTEBands(ctx, bands)
		})
	lockLTE.RunE = networkClientAction(lockLTE.RunE, func(ctx context.Context, client router.RouterClient, args []string) error {
		bands, err := groupMF289FBands(args[0])
		if err != nil {
			return err
		}
		return client.SelectLteBand(ctx, bands)
	})

	unlock := groupWriteAction("unlock", "Remove all band and cell locks", cobra.NoArgs,
		func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, _ []string) error {
			return client.ResetBandCellLocks(ctx)
		})
	unlock.RunE = networkClientAction(unlock.RunE, func(ctx context.Context, client router.RouterClient, _ []string) error {
		return client.SelectLteBand(ctx, nil)
	})

	lockCell := groupWriteAction("lock-nr-cell", "Lock to one 5G cell", cobra.NoArgs,
		func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
			pci, _ := cmd.Flags().GetUint16("pci")
			arfcn, _ := cmd.Flags().GetUint32("arfcn")
			band, _ := cmd.Flags().GetUint16("band")
			if pci > 1007 {
				return fmt.Errorf("PCI must be 0-1007")
			}
			return client.LockNRCell(ctx, g5ts.NRCellLock{PCI: pci, ARFCN: arfcn, Band: band})
		})
	lockCell.Flags().Uint16("pci", 0, "Physical cell ID (0-1007)")
	lockCell.Flags().Uint32("arfcn", 0, "NR ARFCN")
	lockCell.Flags().Uint16("band", 0, "NR band number without n")
	groupRequired(lockCell, "pci", "arfcn", "band")

	setAntenna := groupWriteAction("set-antenna [mode]", "Select internal or external antennas", cobra.ExactArgs(1),
		func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, args []string) error {
			mode, err := groupEnum(args[0], "internal", "external")
			if err != nil {
				return err
			}
			noCheck, _ := cmd.Flags().GetBool("no-check")
			if mode == "external" && !noCheck {
				_, err = client.UseExternalAntenna(ctx)
				return err
			}
			return client.SetAntenna(ctx, g5ts.AntennaMode(mode))
		})
	setAntenna.Flags().Bool("no-check", false, "Keep external antennas even without signal")

	detect := groupAction("detect", "Measure signal quality at the current position (0-4)",
		func(ctx context.Context, client *g5ts.G5tsClient, cmd *cobra.Command, _ []string) error {
			quality, err := client.DetectSignalQuality(ctx)
			if err != nil {
				return err
			}
			if _, err := fmt.Fprintln(cmd.OutOrStdout(), quality); err != nil {
				return err
			}
			location, err := groupStringFlag(cmd, "save")
			if err != nil {
				return err
			}
			if location != nil {
				return client.AddSignalQualityRecord(ctx, *location, quality, time.Now().UnixMilli())
			}
			return nil
		})
	detect.Flags().String("save", "", "Save the result under this location name")

	lockNRSA := groupWriteAction("lock-nr-sa [bands]", "Restrict 5G SA bands (comma separated, or all)", cobra.ExactArgs(1),
		func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
			bands, err := groupParseBands(args[0], g5ts.NRBands[:])
			if err != nil {
				return err
			}
			return client.SetNRSABands(ctx, bands)
		})
	lockNRNSA := groupWriteAction("lock-nr-nsa [bands]", "Restrict 5G NSA bands (comma separated, or all)", cobra.ExactArgs(1),
		func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
			bands, err := groupParseBands(args[0], g5ts.NRBands[:])
			if err != nil {
				return err
			}
			return client.SetNRNSABands(ctx, bands)
		})

	group.AddCommand(
		groupReadAction("info", "Show signal, cell and band information", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.NetworkInfo(ctx)
		}),
		setMode,
		groupReadAction("scan", "Scan for operators (takes a while)", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.ScanNetworks(ctx)
		}),
		groupWriteAction("register [numeric] [rat]", "Register manually on an operator from a scan", cobra.ExactArgs(2),
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
				rat, err := strconv.ParseInt(args[1], 10, 32)
				if err != nil {
					return fmt.Errorf("invalid access technology %q: %w", args[1], err)
				}
				return client.RegisterNetwork(ctx, args[0], int32(rat))
			}),
		groupReadAction("bands", "Show current band and cell locks", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.BandLocks(ctx)
		}),
		lockLTE, lockNRSA, lockNRNSA, lockCell, unlock,
		groupReadAction("antenna", "Show antenna selection and RSRP per antenna", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			state, err := client.AntennaState(ctx)
			if err != nil {
				return nil, err
			}
			rsrp, err := client.AntennaRSRP(ctx)
			if err != nil {
				return nil, err
			}
			return map[string]any{"state": state, "rsrp": rsrp}, nil
		}),
		setAntenna, detect,
		groupWriteAction("detect-cancel", "Cancel a running signal quality measurement", cobra.NoArgs,
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, _ []string) error {
				return client.SignalDetectCancel(ctx)
			}),
		groupReadAction("detect-progress", "Show progress of a running measurement", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.SignalDetectProgress(ctx)
		}),
		groupReadAction("records", "List saved signal quality measurements", func(ctx context.Context, client *g5ts.G5tsClient) (any, error) {
			return client.SignalQualityRecords(ctx)
		}),
		groupWriteAction("rename-record [id] [location]", "Rename a saved measurement", cobra.ExactArgs(2),
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
				return client.RenameSignalQualityRecord(ctx, args[0], args[1])
			}),
		groupWriteAction("delete-record [id]", "Delete a saved measurement", cobra.ExactArgs(1),
			func(ctx context.Context, client *g5ts.G5tsClient, _ *cobra.Command, args []string) error {
				return client.DeleteSignalQualityRecord(ctx, args[0])
			}),
	)
	return group
}

// networkClientAction replaces only the MF289F path while retaining the G5TS
// RunE generated by groupWriteAction.
func networkClientAction(g5RunE func(*cobra.Command, []string) error, mfAction func(context.Context, router.RouterClient, []string) error) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		if groupRouterType(cmd) == "mf289f" {
			return groupWithClient(cmd, func(ctx context.Context, client router.RouterClient) error {
				if err := mfAction(ctx, client, args); err != nil {
					return err
				}
				return groupOK(cmd)
			})
		}
		return g5RunE(cmd, args)
	}
}

func groupNetworkSelection(value string) (g5ts.NetworkSelection, error) {
	switch value {
	case "auto":
		return g5ts.NetworkSelectionAuto, nil
	case "lte-nr":
		return g5ts.NetworkSelectionLTEAndNR, nil
	case "nsa":
		return g5ts.NetworkSelectionNSA, nil
	case "sa":
		return g5ts.NetworkSelectionOnlyNR, nil
	case "lte":
		return g5ts.NetworkSelectionOnlyLTE, nil
	case "gsm", "wcdma":
		return "", fmt.Errorf("GSM/WCDMA only modes are not supported on g5ts")
	default:
		return "", fmt.Errorf("invalid network mode %q", value)
	}
}

func groupNetworkBearer(value string) (router.BearerPreference, error) {
	switch value {
	case "auto":
		return router.BearerPreferenceAuto, nil
	case "lte-nr":
		return router.BearerPreferenceLteAndNr5g, nil
	case "nsa":
		return router.BearerPreferenceNr5gNsa, nil
	case "sa":
		return router.BearerPreferenceOnlyNr5g, nil
	case "lte":
		return router.BearerPreferenceOnlyLte, nil
	case "gsm":
		return router.BearerPreferenceOnlyGsm, nil
	case "wcdma":
		return router.BearerPreferenceOnlyWcdma, nil
	default:
		return "", fmt.Errorf("invalid network mode %q", value)
	}
}

func groupMF289FBands(list string) ([]router.LteBand, error) {
	if strings.EqualFold(list, "all") {
		return nil, nil
	}
	parts := strings.Split(list, ",")
	bands := make([]router.LteBand, 0, len(parts))
	seen := make(map[router.LteBand]bool)
	for _, part := range parts {
		item := strings.TrimLeft(strings.TrimSpace(part), "bB")
		band, err := router.ParseLTEBand(item)
		if err != nil {
			return nil, fmt.Errorf("band %q is not supported on mf289f", item)
		}
		if !seen[band] {
			seen[band] = true
			bands = append(bands, band)
		}
	}
	return bands, nil
}

func groupParseBands(list string, supported []uint16) ([]uint16, error) {
	if strings.EqualFold(list, "all") {
		return append([]uint16(nil), supported...), nil
	}
	parts := strings.Split(list, ",")
	bands := make([]uint16, 0, len(parts))
	for _, part := range parts {
		item := strings.TrimSpace(part)
		if item == "" {
			continue
		}
		if len(item) >= 4 && strings.EqualFold(item[:4], "band") {
			item = item[4:]
		} else if len(item) != 0 && strings.ContainsRune("bBnN", rune(item[0])) {
			item = item[1:]
		}
		band, err := strconv.ParseUint(item, 10, 16)
		if err != nil {
			return nil, fmt.Errorf("invalid band %q", item)
		}
		valid := false
		for _, candidate := range supported {
			if uint16(band) == candidate {
				valid = true
				break
			}
		}
		if !valid {
			return nil, fmt.Errorf("band %d is not supported (supported: %v)", band, supported)
		}
		bands = append(bands, uint16(band))
	}
	return bands, nil
}
