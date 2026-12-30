package windowsroute

import (
	"net/netip"
	"slices"
	"testing"
)

func TestGuardCollectsAndNormalizesHTTPSHints(t *testing.T) {
	answers, err := httpsAddressHints("1 . alpn=h2,h3 ipv4hint=172.66.0.218,162.159.140.220 ipv6hint=2606:4700:7::da port=443")
	if err != nil {
		t.Fatal(err)
	}
	answers = append(answers, netip.MustParseAddr("::ffff:172.66.0.218"))
	got, err := publicGuardAddresses(answers)
	want := []string{"162.159.140.220", "172.66.0.218", "2606:4700:7::da"}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("firewall addresses = %v, error = %v", got, err)
	}
}

func TestGuardRejectsUncoveredHTTPSAlternatives(t *testing.T) {
	for _, record := range []string{
		"0 alternate.example.",
		"1 alternate.example. ipv4hint=1.1.1.1",
		"1 . port=8443",
		"1 . ipv4hint=2606:4700:7::da",
	} {
		if _, err := httpsAddressHints(record); err == nil {
			t.Errorf("unsupported HTTPS alternative accepted: %s", record)
		}
	}
	for _, ip := range []string{"127.77.77.77", "10.1.2.3", "100.64.1.1", "fc00::1", "198.18.0.1"} {
		if _, err := publicGuardAddresses([]netip.Addr{netip.MustParseAddr(ip)}); err == nil {
			t.Errorf("non-public firewall address accepted: %s", ip)
		}
	}
}
