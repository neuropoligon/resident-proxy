package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"slices"
	"strconv"
	"strings"

	"exitnode/internal/agent"
	"exitnode/internal/client"
	"exitnode/internal/routeprofile"
	"exitnode/internal/windowsroute"
)

func main() {
	domain := flag.String("domain", "", "exact HTTPS domain listed in the invitation policy")
	run := flag.Bool("run", false, "listen for the selected domain in an isolated Windows test")
	inviteFile := flag.String("invite-file", "", "read the JSON invitation from a file instead of standard input")
	removeManaged := flag.Bool("remove-managed-rules", false, "explicitly remove the stopped Sandbox managed-app rules")
	var programs []string
	flag.Func("managed-app", "absolute path of a proxy-aware executable to restrict (repeatable, requires -run)", func(path string) error {
		programs = append(programs, path)
		return nil
	})
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if *removeManaged && (*run || *domain != "" || *inviteFile != "" || len(programs) > 0) || !*run && len(programs) > 0 {
		log.Fatal("use -remove-managed-rules alone, or -managed-app with -run")
	}
	var err error
	if *removeManaged {
		err = removeManagedRules(ctx)
	} else {
		err = route(ctx, *domain, *run, *inviteFile, os.Stdin, programs)
	}
	if err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

// GPT: Preview the authenticated owner's terms before activating either listener.
func route(ctx context.Context, domain string, run bool, inviteFile string, input io.Reader, programs []string) error {
	if !routeprofile.ValidDomain(domain) {
		return fmt.Errorf("specify one exact lowercase domain with -domain")
	}
	invite, err := readInvitation(inviteFile, input)
	if err != nil {
		return err
	}
	host, port, splitErr := net.SplitHostPort(invite.Server)
	n, portErr := strconv.Atoi(port)
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	if invite.Version != 1 || invite.Key == "" || len(invite.Key) > 255 ||
		splitErr != nil || portErr != nil || n < 1 || n > 65535 || !routeprofile.ValidDomain(host) || host == domain {
		return fmt.Errorf("invalid invitation or relay conflicts with the selected domain")
	}

	policy, err := client.QueryPolicy(ctx, invite.Server, invite.Key)
	if err != nil {
		return fmt.Errorf("cannot verify the owner policy: %w", err)
	}
	if !slices.Contains(policy.Domains, domain) {
		return fmt.Errorf("the owner does not allow %s", domain)
	}
	fmt.Printf("HTTPS route: %s:443 via %s\n", domain, policy.Owner)
	fmt.Printf("Traffic used / limit (bytes): day %d / %d, month %d / %d. Rate (KiB/s): %d. Zero limit means unlimited.\n",
		policy.DayUsed, policy.DayBytes, policy.MonthUsed, policy.MonthBytes, policy.RateKBps)
	if !run {
		return nil
	}

	cfg := client.Config{Server: invite.Server, Key: invite.Key, TLS: true}
	if len(programs) > 0 {
		return managedProxy(ctx, cfg, domain, programs)
	}

	ln, err := windowsroute.Listen(ctx)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", windowsroute.Address, err)
	}
	fmt.Printf("Listening at %s. The sandbox test must configure the system name mapping.\n", windowsroute.Address)
	manager := client.NewManager(log.Default())
	return manager.ServeFixedHTTPS(ctx, ln, cfg, domain)
}

// GPT: Arm the application rules before starting the domain-aware proxy.
func managedProxy(ctx context.Context, cfg client.Config, domain string, programs []string) error {
	apps, err := windowsroute.OpenManagedApps()
	if err != nil {
		return err
	}
	defer apps.Close()
	guard, err := agent.NewGuard("443")
	if err != nil {
		return err
	}
	listener, err := apps.Listen(ctx)
	if err != nil {
		return err
	}
	defer listener.Close()
	if err := apps.Install(ctx, programs); err != nil {
		return fmt.Errorf("could not enforce managed application rules: %w", err)
	}
	fmt.Printf("Managed HTTPS proxy ready at %s\n", windowsroute.ManagedProxyAddress)
	manager := client.NewManager(log.Default())
	return manager.ServeManagedHTTPS(ctx, listener, cfg, domain, func(ctx context.Context, host string, port int) (string, error) {
		return guard.Resolve(ctx, host, port, "")
	})
}

func removeManagedRules(ctx context.Context) error {
	apps, err := windowsroute.OpenManagedApps()
	if err != nil {
		return err
	}
	defer apps.Close()
	return apps.Remove(ctx)
}

// GPT: Support mapped invitation files in Windows Sandbox without inheriting a stdio handle.
func readInvitation(path string, input io.Reader) (routeprofile.Invitation, error) {
	var invite routeprofile.Invitation
	if path != "" {
		file, err := os.Open(path)
		if err != nil {
			return invite, fmt.Errorf("open invitation file: %w", err)
		}
		defer file.Close()
		input = file
	}
	raw, err := io.ReadAll(io.LimitReader(input, 8193))
	if err != nil {
		return invite, fmt.Errorf("read invitation: %w", err)
	}
	if len(raw) == 0 || len(raw) > 8192 {
		return invite, fmt.Errorf("provide one JSON invitation of at most 8192 bytes")
	}
	if err := json.Unmarshal(raw, &invite); err != nil {
		return invite, fmt.Errorf("invalid JSON invitation")
	}
	return invite, nil
}
