package chttp

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
)

// TLSFingerprints computes the JA4 fingerprint of every TLS ClientHello and
// makes it available to the handlers of the connection's requests.
//
// Wire it up with GetConfigForClient (tls.Config), ConnState (http.Server) and
// Middleware (outermost handler), then read it with JA4.
type TLSFingerprints struct {
	byRemoteAddr sync.Map
}

func (f *TLSFingerprints) GetConfigForClient(hello *tls.ClientHelloInfo) (*tls.Config, error) {
	f.byRemoteAddr.Store(hello.Conn.RemoteAddr().String(), computeJA4(hello))
	return nil, nil
}

func (f *TLSFingerprints) ConnState(c net.Conn, state http.ConnState) {
	if state == http.StateClosed || state == http.StateHijacked {
		f.byRemoteAddr.Delete(c.RemoteAddr().String())
	}
}

type ja4ContextKey struct{}

func (f *TLSFingerprints) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if v, ok := f.byRemoteAddr.Load(r.RemoteAddr); ok {
			r = r.WithContext(context.WithValue(r.Context(), ja4ContextKey{}, v.(string)))
		}
		next.ServeHTTP(w, r)
	})
}

// JA4 returns the JA4 fingerprint of the request's TLS connection, or "" if
// it is unknown.
func JA4(r *http.Request) string {
	v, _ := r.Context().Value(ja4ContextKey{}).(string)
	return v
}

// computeJA4 implements JA4 (https://github.com/FoxIO-LLC/ja4) for TLS over TCP.
func computeJA4(hello *tls.ClientHelloInfo) string {
	version := uint16(0)
	for _, v := range hello.SupportedVersions {
		if !isGREASE(v) && v > version {
			version = v
		}
	}

	sni := "i"
	if hello.ServerName != "" {
		sni = "d"
	}

	ciphers := withoutGREASE(hello.CipherSuites)
	extensions := withoutGREASE(hello.Extensions)

	alpn := "00"
	if len(hello.SupportedProtos) > 0 && hello.SupportedProtos[0] != "" {
		p := hello.SupportedProtos[0]
		first, last := p[0], p[len(p)-1]
		if isAlnum(first) && isAlnum(last) {
			alpn = string([]byte{first, last})
		} else {
			h := hex.EncodeToString([]byte(p))
			alpn = string([]byte{h[0], h[len(h)-1]})
		}
	}

	a := fmt.Sprintf("t%s%s%02d%02d%s",
		ja4Version(version), sni, min(len(ciphers), 99), min(len(extensions), 99), alpn)

	slices.Sort(ciphers)
	b := truncatedHash(hexList(ciphers))

	sorted := []uint16{}
	for _, e := range extensions {
		// SNI and ALPN are already reflected in the first part.
		if e != 0x0000 && e != 0x0010 {
			sorted = append(sorted, e)
		}
	}
	slices.Sort(sorted)
	c := "000000000000"
	if len(sorted) > 0 {
		s := hexList(sorted)
		sigs := []uint16{}
		for _, sig := range hello.SignatureSchemes {
			if !isGREASE(uint16(sig)) {
				sigs = append(sigs, uint16(sig))
			}
		}
		if len(sigs) > 0 {
			s += "_" + hexList(sigs)
		}
		c = truncatedHash(s)
	}

	return a + "_" + b + "_" + c
}

func ja4Version(v uint16) string {
	switch v {
	case tls.VersionTLS13:
		return "13"
	case tls.VersionTLS12:
		return "12"
	case tls.VersionTLS11:
		return "11"
	case tls.VersionTLS10:
		return "10"
	case 0x0300:
		return "s3"
	default:
		return "00"
	}
}

func isGREASE(v uint16) bool {
	return v&0x0f0f == 0x0a0a && v>>8 == v&0xff
}

func withoutGREASE(vs []uint16) []uint16 {
	result := make([]uint16, 0, len(vs))
	for _, v := range vs {
		if !isGREASE(v) {
			result = append(result, v)
		}
	}
	return result
}

func isAlnum(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func hexList(vs []uint16) string {
	parts := make([]string, len(vs))
	for i, v := range vs {
		parts[i] = fmt.Sprintf("%04x", v)
	}
	return strings.Join(parts, ",")
}

func truncatedHash(s string) string {
	if s == "" {
		return "000000000000"
	}
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])[:12]
}
