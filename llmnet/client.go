// Package llmnet supplies the shared LLM HTTP transport and optional local-only policy.
package llmnet

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/cskwork/scopeweaver/locale"
)

// Timeouts bounds the LLM HTTP transport. ResponseHeader is how long to wait
// for the response header after the request has been written; Idle is the
// maximum gap between successive reads of the response body — an SSE wedge
// detector: a stream that stops delivering bytes is torn down. A zero value
// disables the respective knob.
type Timeouts struct {
	ResponseHeader time.Duration
	Idle           time.Duration
}

// DefaultTimeouts suits local models under load: minutes to the first byte is
// normal, so these are wedge detectors, not latency SLOs.
var DefaultTimeouts = Timeouts{ResponseHeader: 5 * time.Minute, Idle: 5 * time.Minute}

var (
	// ErrHeaderTimeout wraps a transport error caused by the response-header
	// deadline expiring.
	ErrHeaderTimeout = errors.New("llmnet: timeout awaiting response headers")
	// ErrIdleTimeout wraps a response-body read that stalled past the idle
	// window and was torn down.
	ErrIdleTimeout = errors.New("llmnet: idle response read timeout")
)

// IsLocalAddress accepts loopback, RFC1918, and IPv6 unique-local addresses.
func IsLocalAddress(ip netip.Addr) bool {
	ip = ip.Unmap()
	return ip.IsLoopback() || ip.IsPrivate()
}

// IsLocalEndpoint only accepts explicit endpoints whose current destinations are all local.
func IsLocalEndpoint(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", u.Hostname())
	if err != nil || len(ips) == 0 {
		return false
	}
	for _, ip := range ips {
		if !IsLocalAddress(ip) {
			return false
		}
	}
	return true
}

// strictDestinationAllowed is separate from keyless/auth endpoint classification.
func strictDestinationAllowed(ip netip.Addr, prefixes []netip.Prefix) bool {
	ip = ip.Unmap()
	if !ip.IsValid() || ip.IsLinkLocalUnicast() || ip.IsMulticast() || ip.IsUnspecified() {
		return false
	}
	if ip.IsLoopback() {
		return true
	}
	for _, p := range prefixes {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}

func strictDestinationError(host string, ip netip.Addr) error {
	return locale.Errorf("local_llm_only: LLM destination %s (%s) is not loopback or allowlisted", host, ip)
}

func strictDialer(prefixes []netip.Prefix) *net.Dialer {
	return &net.Dialer{
		Timeout:   30 * time.Second,
		KeepAlive: 30 * time.Second,
		Control: func(network, address string, _ syscall.RawConn) error {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return err
			}
			ip, err := netip.ParseAddr(host)
			if err != nil {
				return err
			}
			if !strictDestinationAllowed(ip, prefixes) {
				return strictDestinationError(host, ip)
			}
			return nil
		},
	}
}

func strictRedirectError() error {
	return locale.Errorf("local_llm_only: redirects are not allowed")
}

// NewClient preserves direct-by-default networking; strict mode rejects proxies
// and redirects, and checks the resolved IP and actual socket destination.
// Uses DefaultTimeouts for wedge detection.
func NewClient(proxy string, strict bool, allowedCIDRs []string) (*http.Client, error) {
	return NewClientTimeouts(proxy, strict, allowedCIDRs, DefaultTimeouts)
}

// NewClientTimeouts is NewClient with an explicit wedge-detection budget.
func NewClientTimeouts(proxy string, strict bool, allowedCIDRs []string, t Timeouts) (*http.Client, error) {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.Proxy = nil
	proxy = strings.TrimSpace(proxy)
	if strict && proxy != "" {
		return nil, locale.Errorf("local_llm_only: proxies are not allowed")
	}
	if proxy != "" {
		u, err := url.Parse(proxy)
		if err != nil {
			return nil, locale.Errorf("llm: invalid proxy: %w", err)
		}
		if u.Hostname() == "" {
			return nil, locale.Errorf("llm: proxy requires a host")
		}
		switch u.Scheme {
		case "http", "https", "socks5":
		default:
			return nil, locale.Errorf("llm: unsupported proxy scheme %q (use http, https or socks5)", u.Scheme)
		}
		tr.Proxy = http.ProxyURL(u)
	}
	var prefixes []netip.Prefix
	for _, cidr := range allowedCIDRs {
		p, err := netip.ParsePrefix(strings.TrimSpace(cidr))
		if err != nil {
			return nil, locale.Errorf("local_llm_only: invalid allowed CIDR %q: %w", cidr, err)
		}
		prefixes = append(prefixes, p)
	}
	if strict {
		dialer := strictDialer(prefixes)
		tr.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(address)
			if err != nil {
				return nil, err
			}
			ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
			if err != nil {
				return nil, err
			}
			if len(ips) == 0 {
				return nil, locale.Errorf("local_llm_only: no addresses for %s", host)
			}
			// Reject any untrusted DNS answer, then dial the exact checked IP.
			for _, ip := range ips {
				if !strictDestinationAllowed(ip, prefixes) {
					return nil, strictDestinationError(host, ip)
				}
			}
			var last error
			for _, ip := range ips {
				conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
				if err == nil {
					return conn, nil
				}
				last = err
			}
			return nil, last
		}
	}
	// Wedge detection applies to strict and non-strict pools alike: a hung LLM
	// backend must surface as ErrHeaderTimeout rather than block forever.
	tr.ResponseHeaderTimeout = t.ResponseHeader
	client := &http.Client{Transport: timeoutTransport{base: tr, idle: t.Idle}}
	if strict {
		client.CheckRedirect = func(*http.Request, []*http.Request) error { return strictRedirectError() }
	}
	return client, nil
}

// timeoutTransport rewrites net/http's response-header timeout error so
// callers can errors.Is it (the stdlib exports no sentinel), and wraps each
// response body in an idleBody when idle > 0 so a stalled stream tears down
// with ErrIdleTimeout instead of blocking forever.
type timeoutTransport struct {
	base http.RoundTripper
	idle time.Duration
}

func (t timeoutTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.base.RoundTrip(req)
	if err != nil {
		if strings.Contains(err.Error(), "timeout awaiting response headers") {
			return nil, fmt.Errorf("%w: %v", ErrHeaderTimeout, err)
		}
		return resp, err
	}
	if t.idle > 0 && resp != nil && resp.Body != nil && resp.Body != http.NoBody {
		resp.Body = newIdleBody(resp.Body, t.idle)
	}
	return resp, nil
}

// idleBody tears down a stalled response body: every Read re-arms a timer that
// closes the underlying body when it fires, so a stream that stops delivering
// bytes fails with ErrIdleTimeout instead of blocking the reader forever.
type idleBody struct {
	body  io.ReadCloser
	idle  time.Duration
	mu    sync.Mutex
	timer *time.Timer
	fired bool
}

func newIdleBody(body io.ReadCloser, idle time.Duration) *idleBody {
	b := &idleBody{body: body, idle: idle}
	b.arm()
	return b
}

func (b *idleBody) arm() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.timer == nil {
		b.timer = time.AfterFunc(b.idle, b.timeout)
	} else {
		b.timer.Reset(b.idle)
	}
}

func (b *idleBody) timeout() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.fired = true
	b.body.Close()
}

func (b *idleBody) Read(p []byte) (int, error) {
	n, err := b.body.Read(p)
	if err != nil {
		b.mu.Lock()
		fired := b.fired
		b.mu.Unlock()
		if fired {
			return n, fmt.Errorf("%w: %v", ErrIdleTimeout, err)
		}
		return n, err
	}
	b.arm()
	return n, nil
}

func (b *idleBody) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.timer != nil {
		b.timer.Stop()
	}
	return b.body.Close()
}

// policyTransport re-evaluates policy before every request, including connection
// reuse. Strict transports have separate pools, so a live toggle cannot reuse an
// external connection established before local-only mode was enabled.
type policyTransport struct {
	proxy    string
	resolve  func() (bool, []string)
	timeouts Timeouts
	normal   http.RoundTripper
	mu       sync.Mutex
	guarded  map[string]http.RoundTripper
}

func (t *policyTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	strict, cidrs := t.resolve()
	if !strict {
		return t.normal.RoundTrip(req)
	}
	// A toggle can occur after CheckRedirect but before this round trip.
	if req.Response != nil {
		return nil, strictRedirectError()
	}
	// Quote every element so malformed policies cannot alias a valid cached pool.
	key := fmt.Sprintf("%q", cidrs)
	t.mu.Lock()
	tr := t.guarded[key]
	if tr == nil {
		client, err := NewClientTimeouts(t.proxy, true, cidrs, t.timeouts)
		if err != nil {
			t.mu.Unlock()
			return nil, err
		}
		tr = client.Transport
		t.guarded[key] = tr
	}
	t.mu.Unlock()
	return tr.RoundTrip(req)
}

// NewClientWithPolicy applies the current policy to each request using
// DefaultTimeouts for wedge detection. The resolver must be safe for
// concurrent calls and returns owned or immutable CIDR slices.
func NewClientWithPolicy(proxy string, resolve func() (bool, []string)) (*http.Client, error) {
	return NewClientWithPolicyTimeouts(proxy, resolve, DefaultTimeouts)
}

// NewClientWithPolicyTimeouts is NewClientWithPolicy with an explicit
// wedge-detection budget applied to the normal pool and every guarded pool.
func NewClientWithPolicyTimeouts(proxy string, resolve func() (bool, []string), t Timeouts) (*http.Client, error) {
	normal, err := NewClientTimeouts(proxy, false, nil, t)
	if err != nil {
		return nil, err
	}
	return &http.Client{
		Transport: &policyTransport{proxy: proxy, resolve: resolve, timeouts: t, normal: normal.Transport, guarded: map[string]http.RoundTripper{}},
		CheckRedirect: func(_ *http.Request, via []*http.Request) error {
			strict, _ := resolve()
			if strict {
				return strictRedirectError()
			}
			if len(via) >= 10 {
				return errors.New("stopped after 10 redirects")
			}
			return nil
		},
	}, nil
}
