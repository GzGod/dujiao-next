// Package origin provisions new reseller domains through the local TLS worker.
package origin

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"

	"github.com/dujiao-next/internal/modules/reseller/domain"
)

var hostname = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)
var tokenPattern = regexp.MustCompile(`^[a-f0-9]{48}$`)

type resolver interface {
	LookupTXT(context.Context, string) ([]string, error)
	LookupNetIP(context.Context, string, string) ([]netip.Addr, error)
}
type Provider struct {
	resolver  resolver
	IP        netip.Addr
	Directory string
}

func (p Provider) Check(ctx context.Context, row domain.Domain) (string, *domain.DomainDNS, error) {
	// Existing domains retain their current ingress during the coordinated migration.
	if row.VerificationToken == "" {
		return "", nil, nil
	}
	host, token := row.Domain, row.VerificationToken
	if len(host) > 253 || !hostname.MatchString(host) || !tokenPattern.MatchString(token) || !p.IP.Is4() {
		return "", nil, errors.New("invalid origin configuration")
	}
	dns := row.DNS
	if dns == nil || dns.A != p.IP.String() || dns.TXTValue != token {
		return "", nil, errors.New("missing origin DNS instructions")
	}
	instructions := *dns
	dns = &instructions
	dns.ErrorCode = ""
	dns.Status = "pending_dns"
	id := "origin:" + token
	if row.DNS.Status == "ready" && row.ProviderID == id && row.Status == domain.DomainStatusActive && row.VerificationStatus == domain.DomainVerificationVerified {
		dns.Status = "ready"
		return id, dns, nil
	}
	r := p.resolver
	if r == nil {
		r = net.DefaultResolver
	}
	records, err := r.LookupTXT(ctx, "_xuegao-verify."+host)
	if err != nil {
		var e *net.DNSError
		if errors.As(err, &e) && e.IsNotFound {
			return id, dns, nil
		}
		return "", nil, err
	}
	owned := false
	for _, record := range records {
		if record == token {
			owned = true
			break
		}
	}
	if !owned {
		return id, dns, nil
	}
	ips, err := r.LookupNetIP(ctx, "ip", host)
	if err != nil {
		var e *net.DNSError
		if errors.As(err, &e) && e.IsNotFound {
			return id, dns, nil
		}
		return "", nil, err
	}
	if len(ips) == 0 {
		return id, dns, nil
	}
	for _, ip := range ips {
		if ip.Unmap() != p.IP {
			return id, dns, nil
		}
	}
	dns.Status = "pending_tls"
	marker, err := os.ReadFile(filepath.Join(p.Directory, "ready", token))
	if err == nil && string(marker) == host {
		dns.Status = "ready"
		return id, dns, nil
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", nil, err
	}
	// Rename atomically so the worker never sees a partial hostname.
	dir := filepath.Join(p.Directory, "requests")
	f, err := os.CreateTemp(dir, ".request-")
	if err != nil {
		return "", nil, err
	}
	defer os.Remove(f.Name())
	_, err = f.WriteString(host)
	closeErr := f.Close()
	if err != nil {
		return "", nil, err
	}
	if closeErr != nil {
		return "", nil, closeErr
	}
	if err = os.Rename(f.Name(), filepath.Join(dir, token)); err != nil {
		return "", nil, err
	}
	return id, dns, nil
}
