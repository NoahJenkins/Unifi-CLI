package cli

import (
	"context"
	"fmt"
	"strconv"

	"github.com/noahjenkins/unifi-cli/internal/domain"
	"github.com/noahjenkins/unifi-cli/internal/plan"
	"github.com/noahjenkins/unifi-cli/internal/render"
	"github.com/spf13/cobra"
)

func newNetworkCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "network",
		Short: "Manage UniFi networks (LAN/VLAN/WAN)",
	}
	cmd.AddCommand(
		newNetworkListCmd(),
		newNetworkGetCmd(),
		newNetworkCreateCmd(),
		newNetworkUpdateCmd(),
		newNetworkDeleteCmd(),
	)
	return cmd
}

func newNetworkListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List networks",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runNetworkList()
		},
	}
}

func newNetworkGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <id>",
		Short: "Get a network by id or name",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runNetworkGet(args[0])
		},
	}
}

// networkFlags holds the flags that network create and update share.
type networkFlags struct {
	in   domain.NetworkInput
	vlan int
}

func (f *networkFlags) bind(cmd *cobra.Command, relayHelp, dnsHelp string) {
	flags := cmd.Flags()
	flags.StringVar(&f.in.Name, "name", "", "network name")
	flags.IntVar(&f.vlan, "vlan", 0, "VLAN id")
	flags.StringVar(&f.in.Subnet, "subnet", "", "subnet CIDR (gateway/prefix)")
	flags.StringVar(&f.in.Purpose, "management", "", "management mode (gateway|switch|unmanaged)")
	flags.StringVar(&f.in.DeviceID, "device", "", "L3 switch device ID for switch management")
	flags.BoolVar(&f.in.Enabled, "enabled", true, "network enabled")
	flags.StringVar(&f.in.DHCPMode, "dhcp-mode", "", "DHCP mode (none|server|relay)")
	flags.StringVar(&f.in.DHCPRangeStart, "dhcp-range-start", "", "first DHCP server address")
	flags.StringVar(&f.in.DHCPRangeStop, "dhcp-range-end", "", "last DHCP server address")
	flags.IntVar(&f.in.DHCPLeaseTimeSeconds, "dhcp-lease-seconds", 0, "DHCP lease duration in seconds")
	flags.BoolVar(&f.in.DHCPConflictDetectionEnabled, "dhcp-conflict-detection", false, "ping before assigning a DHCP address")
	flags.StringSliceVar(&f.in.DHCPRelayServerIPAddresses, "dhcp-relay-server", nil, relayHelp)
	flags.StringSliceVar(&f.in.DNSServerIPAddresses, "dns-server", nil, dnsHelp)
	flags.StringVar(&f.in.DomainName, "domain-name", "", "DHCP domain name")
}

// input returns the flag values, marking the ones the user set.
func (f *networkFlags) input(cmd *cobra.Command) domain.NetworkInput {
	changed := cmd.Flags().Changed
	in := f.in
	in.SetName = changed("name")
	in.SetPurpose = changed("management")
	in.SetEnabled = changed("enabled")
	in.SetDeviceID = changed("device")
	in.SetSubnet = changed("subnet")
	in.SetDHCPMode = changed("dhcp-mode")
	in.SetDHCPRangeStart = changed("dhcp-range-start")
	in.SetDHCPRangeStop = changed("dhcp-range-end")
	in.SetDHCPLeaseTimeSeconds = changed("dhcp-lease-seconds")
	in.SetDHCPConflictDetectionEnabled = changed("dhcp-conflict-detection")
	in.SetDHCPRelayServerIPAddresses = changed("dhcp-relay-server")
	in.SetDNSServerIPAddresses = changed("dns-server")
	in.SetDomainName = changed("domain-name")
	if changed("vlan") {
		in.VLAN = &f.vlan
	}
	return in
}

func newNetworkCreateCmd() *cobra.Command {
	var flags networkFlags
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a network",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runNetworkCreate(flags.input(cmd))
		},
	}
	flags.bind(cmd, "DHCP relay server IPv4 address; repeat for more than one", "DHCP DNS server address; repeat for more than one")
	_ = cmd.MarkFlagRequired("name")
	_ = cmd.MarkFlagRequired("management")
	return cmd
}

func newNetworkUpdateCmd() *cobra.Command {
	var flags networkFlags
	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update a network",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			in := flags.input(cmd)
			in.SetMDNSForwardingEnabled = cmd.Flags().Changed("mdns-forwarding")
			return runNetworkUpdate(args[0], in)
		},
	}
	flags.bind(cmd, "complete DHCP relay server IPv4 address replacement", "complete DHCP DNS server address replacement")
	cmd.Flags().BoolVar(&flags.in.ClearDomainName, "clear-domain-name", false, "clear the DHCP domain name")
	cmd.Flags().BoolVar(&flags.in.MDNSForwardingEnabled, "mdns-forwarding", false, "gateway network mDNS forwarding (true|false)")
	return cmd
}

func newNetworkDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a network (destructive under safe_mode)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runNetworkDelete(args[0])
		},
	}
}

func runNetworkList() error {
	rt, err := loadRuntime(true)
	if err != nil {
		return emitErr("network", "list", err)
	}
	svc := domain.NewNetworkService(rt.Client)
	items, err := svc.List(context.Background())
	if err != nil || rt.JSON {
		return emitRead(rt, "network", "list", items, err)
	}
	headers := []string{"NAME", "PURPOSE", "VLAN", "SUBNET", "DHCP", "WAN", "MDNS"}
	rows := make([][]string, 0, len(items))
	for _, n := range items {
		vlan := ""
		if n.VLAN != nil {
			vlan = strconv.Itoa(*n.VLAN)
		}
		rows = append(rows, []string{
			n.Name,
			n.Purpose,
			vlan,
			n.Subnet,
			strconv.FormatBool(n.DHCPEnabled),
			strconv.FormatBool(n.WAN),
			networkMDNSText(n),
		})
	}
	return render.WriteTable(rt.Out, headers, rows)
}

func runNetworkGet(id string) error {
	rt, err := loadRuntime(true)
	if err != nil {
		return emitErr("network", "get", err)
	}
	svc := domain.NewNetworkService(rt.Client)
	n, err := svc.Get(context.Background(), id)
	if err != nil || rt.JSON {
		return emitRead(rt, "network", "get", n, err)
	}
	fmt.Fprintf(rt.Out, "id: %s\n", render.SafeText(n.ID))
	fmt.Fprintf(rt.Out, "name: %s\n", render.SafeText(n.Name))
	fmt.Fprintf(rt.Out, "purpose: %s\n", render.SafeText(n.Purpose))
	if n.VLAN != nil {
		fmt.Fprintf(rt.Out, "vlan: %d\n", *n.VLAN)
	} else {
		fmt.Fprintf(rt.Out, "vlan:\n")
	}
	fmt.Fprintf(rt.Out, "subnet: %s\n", render.SafeText(n.Subnet))
	fmt.Fprintf(rt.Out, "dhcp_enabled: %s\n", strconv.FormatBool(n.DHCPEnabled))
	fmt.Fprintf(rt.Out, "domain_name: %s\n", render.SafeText(n.DomainName))
	fmt.Fprintf(rt.Out, "wan: %s\n", strconv.FormatBool(n.WAN))
	fmt.Fprintf(rt.Out, "mdns_forwarding_enabled: %s\n", networkMDNSText(n))
	return nil
}

// networkMDNSText is empty when the controller uses the site default.
func networkMDNSText(n domain.Network) string {
	if n.MDNSForwardingEnabled == nil {
		return ""
	}
	return strconv.FormatBool(*n.MDNSForwardingEnabled)
}

func runNetworkCreate(in domain.NetworkInput) error {
	rt, err := loadRuntime(true)
	if err != nil {
		return emitErr("network", "create", err)
	}
	svc := domain.NewNetworkService(rt.Client)
	ctx := context.Background()
	code := RunPreparedMutation(rt, "network", "create",
		func() (plan.PreparedMutation, error) {
			p, err := svc.Create(ctx, in)
			if err != nil {
				return plan.PreparedMutation{}, err
			}
			risk, experimental := task7MutationPolicy("network", "create")
			return plan.Untargeted(p, risk, experimental), nil
		},
		nil,
		func(target plan.Target) (any, error) {
			return svc.ApplyCreate(ctx, in)
		},
	)
	return emittedExit(code)
}

func runNetworkUpdate(id string, in domain.NetworkInput) error {
	rt, err := loadRuntime(true)
	if err != nil {
		return emitErr("network", "update", err)
	}
	svc, ctx := domain.NewNetworkService(rt.Client), context.Background()
	risk, experimental := task7MutationPolicy("network", "update")
	return runTargetedMutation(rt, "network", "update", id, risk, experimental,
		func(query string) (plan.Plan, domain.Network, error) { return svc.Update(ctx, query, in) },
		func(target plan.Target) (any, error) { return svc.ApplyUpdatePrepared(ctx, target, target.ID(), in) })
}

func runNetworkDelete(id string) error {
	rt, err := loadRuntime(true)
	if err != nil {
		return emitErr("network", "delete", err)
	}
	svc, ctx := domain.NewNetworkService(rt.Client), context.Background()
	risk, experimental := task7MutationPolicy("network", "delete")
	return runTargetedMutation(rt, "network", "delete", id, risk, experimental,
		func(query string) (plan.Plan, domain.Network, error) { return svc.Delete(ctx, query) },
		func(target plan.Target) (any, error) { return svc.ApplyDeletePrepared(ctx, target, target.ID()) })
}
