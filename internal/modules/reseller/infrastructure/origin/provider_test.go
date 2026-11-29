package origin

import (
	"context"
	"github.com/dujiao-next/internal/modules/reseller/domain"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fakeDNS struct {
	txt string
	ips []netip.Addr
}

func (d *fakeDNS) LookupTXT(context.Context, string) ([]string, error) { return []string{d.txt}, nil }
func (d *fakeDNS) LookupNetIP(context.Context, string, string) ([]netip.Addr, error) {
	return d.ips, nil
}
func TestProofAddressAndTLSRequired(t *testing.T) {
	ip := netip.MustParseAddr("192.0.2.1")
	f := &fakeDNS{ips: []netip.Addr{ip}}
	p := Provider{IP: ip, Directory: t.TempDir(), resolver: f}
	for _, d := range []string{"requests", "ready"} {
		if err := os.Mkdir(filepath.Join(p.Directory, d), 0700); err != nil {
			t.Fatal(err)
		}
	}
	token := strings.Repeat("ab", 24)
	row := domain.Domain{Domain: "store.example.org", VerificationToken: token, DNS: &domain.DomainDNS{A: ip.String(), TXTValue: token}}
	check := func(status string) {
		t.Helper()
		_, dns, err := p.Check(context.Background(), row)
		if err != nil || dns.Status != status {
			t.Fatalf("status=%v err=%v", dns, err)
		}
	}
	check("pending_dns")
	f.txt = token
	f.ips = append(f.ips, netip.MustParseAddr("2001:db8::1"))
	check("pending_dns")
	path := filepath.Join(p.Directory, "requests", token)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("premature TLS request")
	}
	f.ips = f.ips[:1]
	check("pending_tls")
	if b, err := os.ReadFile(path); err != nil || string(b) != row.Domain {
		t.Fatal("missing TLS request")
	}
	if err := os.WriteFile(filepath.Join(p.Directory, "ready", token), []byte(row.Domain), 0600); err != nil {
		t.Fatal(err)
	}
	check("ready")
}
