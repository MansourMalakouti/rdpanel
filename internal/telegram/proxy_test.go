package telegram

import (
	"context"
	"encoding/binary"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestValidAndMaskProxyURL(t *testing.T) {
	for _, valid := range []string{
		"",
		"http://127.0.0.1:8080",
		"https://user:pass@proxy.example.com:8443",
		"socks5://127.0.0.1:1080",
		"socks5h://alice:s3cr3t@10.0.0.2:1080",
	} {
		if !ValidProxyURL(valid) {
			t.Errorf("expected ValidProxyURL(%q) == true", valid)
		}
	}
	for _, invalid := range []string{
		"ftp://proxy:21",
		"http://",
		"not a url",
	} {
		if ValidProxyURL(invalid) {
			t.Errorf("expected ValidProxyURL(%q) == false", invalid)
		}
	}
	if got := MaskProxyURL("socks5h://alice:s3cr3t@10.0.0.2:1080"); got != "socks5h://alice:%2A%2A%2A@10.0.0.2:1080" && got != "socks5h://alice:***@10.0.0.2:1080" {
		t.Errorf("unexpected MaskProxyURL output: %q", got)
	}
	if got := MaskProxyURL("http://127.0.0.1:8080"); got != "http://127.0.0.1:8080" {
		t.Errorf("unexpected MaskProxyURL output without userinfo: %q", got)
	}
}

func TestHTTPProxyRouting(t *testing.T) {
	var hit atomic.Bool
	proxySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hit.Store(true)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer proxySrv.Close()

	svc := New(Config{
		APIBase:      "http://api.telegram.invalid",
		ResolveProxy: func(context.Context) string { return proxySrv.URL },
	})
	if err := svc.Send(context.Background(), "123:tok", "-100", "", "hello"); err != nil {
		t.Fatalf("Send via HTTP proxy: %v", err)
	}
	if !hit.Load() {
		t.Fatal("expected request to be routed through HTTP proxy")
	}
}

func TestSOCKS5ProxyHandshakeAndDial(t *testing.T) {
	// Target HTTP server.
	targetSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer targetSrv.Close()

	// Minimal RFC 1928 + RFC 1929 SOCKS5 server.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	var authChecked atomic.Bool
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				buf := make([]byte, 256)
				n, err := c.Read(buf)
				if err != nil || n < 3 || buf[0] != 0x05 {
					return
				}
				// Require username/password auth (0x02).
				_, _ = c.Write([]byte{0x05, 0x02})
				n, err = c.Read(buf)
				if err != nil || n < 5 || buf[0] != 0x01 {
					return
				}
				uLen := int(buf[1])
				user := string(buf[2 : 2+uLen])
				pLen := int(buf[2+uLen])
				pass := string(buf[3+uLen : 3+uLen+pLen])
				if user != "tguser" || pass != "tgpass" {
					_, _ = c.Write([]byte{0x01, 0x01})
					return
				}
				authChecked.Store(true)
				_, _ = c.Write([]byte{0x01, 0x00})

				// Read CONNECT request.
				var hdr [4]byte
				if _, err := io.ReadFull(c, hdr[:]); err != nil || hdr[0] != 0x05 || hdr[1] != 0x01 {
					return
				}
				var host string
				switch hdr[3] {
				case 0x01:
					var ip [4]byte
					if _, err := io.ReadFull(c, ip[:]); err != nil {
						return
					}
					host = net.IP(ip[:]).String()
				case 0x03:
					var l [1]byte
					if _, err := io.ReadFull(c, l[:]); err != nil {
						return
					}
					b := make([]byte, l[0])
					if _, err := io.ReadFull(c, b); err != nil {
						return
					}
					host = string(b)
				default:
					return
				}
				var portB [2]byte
				if _, err := io.ReadFull(c, portB[:]); err != nil {
					return
				}
				port := binary.BigEndian.Uint16(portB[:])
				upstream, err := net.Dial("tcp", net.JoinHostPort(host, strconvItoa(int(port))))
				if err != nil {
					_, _ = c.Write([]byte{0x05, 0x05, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
					return
				}
				defer upstream.Close()
				_, _ = c.Write([]byte{0x05, 0x00, 0x00, 0x01, 127, 0, 0, 1, 0, 0})
				go io.Copy(upstream, c)
				_, _ = io.Copy(c, upstream)
			}(c)
		}
	}()

	svc := New(Config{
		APIBase:      targetSrv.URL,
		ResolveProxy: func(context.Context) string { return "socks5h://tguser:tgpass@" + ln.Addr().String() },
	})
	if err := svc.Send(context.Background(), "123:tok", "-100", "", "hello socks5"); err != nil {
		t.Fatalf("Send via SOCKS5 proxy: %v", err)
	}
	if !authChecked.Load() {
		t.Fatal("expected SOCKS5 username/password auth to be verified")
	}
}

func strconvItoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b [16]byte
	pos := len(b)
	for i > 0 {
		pos--
		b[pos] = byte('0' + i%10)
		i /= 10
	}
	return string(b[pos:])
}
