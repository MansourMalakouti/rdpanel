package telegram

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// ValidProxyURL reports whether raw is empty or a supported proxy URL
// (http, https, socks5, socks5h with a host).
func ValidProxyURL(raw string) bool {
	if raw == "" {
		return true
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return false
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https", "socks5", "socks5h":
		return true
	default:
		return false
	}
}

// MaskProxyURL returns raw with any embedded password replaced by "***".
func MaskProxyURL(raw string) string {
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	if u.User != nil {
		if _, hasPass := u.User.Password(); hasPass {
			u.User = url.UserPassword(u.User.Username(), "***")
		}
	}
	return u.String()
}

// newProxyTransport builds an *http.Transport configured for proxyURL
// (http://, https://, socks5://, socks5h://).
func newProxyTransport(proxyURL string) (*http.Transport, error) {
	u, err := url.Parse(proxyURL)
	if err != nil || u.Host == "" {
		return nil, errors.New("telegram: invalid proxy URL")
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
		return &http.Transport{
			Proxy: http.ProxyURL(u),
		}, nil
	case "socks5", "socks5h":
		d := newSOCKS5Dialer(u)
		return &http.Transport{
			DialContext: d.DialContext,
		}, nil
	default:
		return nil, fmt.Errorf("telegram: unsupported proxy scheme %q", u.Scheme)
	}
}

type socks5Dialer struct {
	proxyAddr string
	username  string
	password  string
	hasAuth   bool
}

func newSOCKS5Dialer(u *url.URL) *socks5Dialer {
	d := &socks5Dialer{proxyAddr: u.Host}
	if u.User != nil {
		d.username = u.User.Username()
		d.password, _ = u.User.Password()
		d.hasAuth = d.username != "" || d.password != ""
	}
	return d
}

// DialContext connects to addr through the SOCKS5 proxy (RFC 1928 / RFC 1929).
func (d *socks5Dialer) DialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	if network != "tcp" && network != "tcp4" && network != "tcp6" {
		return nil, fmt.Errorf("socks5: unsupported network %q", network)
	}
	host, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, fmt.Errorf("socks5: invalid target %q: %w", addr, err)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		return nil, fmt.Errorf("socks5: invalid port %q", portStr)
	}

	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "tcp", d.proxyAddr)
	if err != nil {
		return nil, fmt.Errorf("socks5: dial proxy: %w", err)
	}

	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	} else {
		_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
	}

	if err := d.handshake(conn, host, uint16(port)); err != nil {
		_ = conn.Close()
		return nil, err
	}
	_ = conn.SetDeadline(time.Time{})
	return conn, nil
}

func (d *socks5Dialer) handshake(conn net.Conn, host string, port uint16) error {
	// 1. Greeting
	var greeting []byte
	if d.hasAuth {
		greeting = []byte{0x05, 0x02, 0x00, 0x02}
	} else {
		greeting = []byte{0x05, 0x01, 0x00}
	}
	if _, err := conn.Write(greeting); err != nil {
		return fmt.Errorf("socks5: write greeting: %w", err)
	}
	var sel [2]byte
	if _, err := io.ReadFull(conn, sel[:]); err != nil {
		return fmt.Errorf("socks5: read method: %w", err)
	}
	if sel[0] != 0x05 {
		return fmt.Errorf("socks5: unexpected version %d", sel[0])
	}
	switch sel[1] {
	case 0x00:
		// No authentication required.
	case 0x02:
		if !d.hasAuth {
			return errors.New("socks5: proxy requires authentication")
		}
		if len(d.username) > 255 || len(d.password) > 255 {
			return errors.New("socks5: credentials too long")
		}
		authReq := make([]byte, 0, 3+len(d.username)+len(d.password))
		authReq = append(authReq, 0x01, byte(len(d.username)))
		authReq = append(authReq, d.username...)
		authReq = append(authReq, byte(len(d.password)))
		authReq = append(authReq, d.password...)
		if _, err := conn.Write(authReq); err != nil {
			return fmt.Errorf("socks5: write auth: %w", err)
		}
		var authResp [2]byte
		if _, err := io.ReadFull(conn, authResp[:]); err != nil {
			return fmt.Errorf("socks5: read auth response: %w", err)
		}
		if authResp[1] != 0x00 {
			return errors.New("socks5: authentication failed")
		}
	default:
		return fmt.Errorf("socks5: unsupported auth method 0x%02x", sel[1])
	}

	// 2. CONNECT request
	req := make([]byte, 0, 7+len(host))
	req = append(req, 0x05, 0x01, 0x00)
	if ip := net.ParseIP(host); ip != nil {
		if ip4 := ip.To4(); ip4 != nil {
			req = append(req, 0x01)
			req = append(req, ip4...)
		} else {
			req = append(req, 0x04)
			req = append(req, ip.To16()...)
		}
	} else {
		if len(host) > 255 {
			return errors.New("socks5: hostname too long")
		}
		req = append(req, 0x03, byte(len(host)))
		req = append(req, host...)
	}
	var portBuf [2]byte
	binary.BigEndian.PutUint16(portBuf[:], port)
	req = append(req, portBuf[:]...)
	if _, err := conn.Write(req); err != nil {
		return fmt.Errorf("socks5: write connect: %w", err)
	}

	// 3. CONNECT reply
	var hdr [4]byte
	if _, err := io.ReadFull(conn, hdr[:]); err != nil {
		return fmt.Errorf("socks5: read reply: %w", err)
	}
	if hdr[0] != 0x05 {
		return fmt.Errorf("socks5: unexpected reply version %d", hdr[0])
	}
	if hdr[1] != 0x00 {
		return fmt.Errorf("socks5: connect failed with code 0x%02x", hdr[1])
	}
	var discardLen int
	switch hdr[3] {
	case 0x01:
		discardLen = 4 + 2
	case 0x04:
		discardLen = 16 + 2
	case 0x03:
		var ln [1]byte
		if _, err := io.ReadFull(conn, ln[:]); err != nil {
			return fmt.Errorf("socks5: read domain len: %w", err)
		}
		discardLen = int(ln[0]) + 2
	default:
		return fmt.Errorf("socks5: unknown address type 0x%02x", hdr[3])
	}
	if _, err := io.CopyN(io.Discard, conn, int64(discardLen)); err != nil {
		return fmt.Errorf("socks5: read bound addr: %w", err)
	}
	return nil
}
