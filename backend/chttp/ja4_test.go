package chttp

import (
	"crypto/tls"
	"testing"
)

func TestComputeJA4(t *testing.T) {
	// The Chrome example from https://github.com/FoxIO-LLC/ja4, with GREASE
	// values and extensions in a shuffled order as Chrome sends them.
	hello := &tls.ClientHelloInfo{
		ServerName: "verbum.by",
		CipherSuites: []uint16{
			0x0a0a, 0x1301, 0x1302, 0x1303, 0xc02b, 0xc02f, 0xc02c, 0xc030,
			0xcca9, 0xcca8, 0xc013, 0xc014, 0x009c, 0x009d, 0x002f, 0x0035,
		},
		Extensions: []uint16{
			0x1a1a, 0x0033, 0x0010, 0x002d, 0x0000, 0x0005, 0x4469, 0x000a,
			0x0023, 0x002b, 0x0017, 0x001b, 0x000d, 0x0012, 0xff01, 0x000b,
			0x0015, 0x2a2a,
		},
		SignatureSchemes: []tls.SignatureScheme{
			0x0403, 0x0804, 0x0401, 0x0503, 0x0805, 0x0501, 0x0806, 0x0601,
		},
		SupportedProtos:   []string{"h2", "http/1.1"},
		SupportedVersions: []uint16{0x3a3a, tls.VersionTLS13, tls.VersionTLS12},
	}

	want := "t13d1516h2_8daaf6152771_e5627efa2ab1"
	if got := computeJA4(hello); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestComputeJA4Minimal(t *testing.T) {
	hello := &tls.ClientHelloInfo{
		CipherSuites:      []uint16{0x1301},
		SupportedVersions: []uint16{tls.VersionTLS12},
	}

	want := "t12i010000_" + truncatedHash("1301") + "_000000000000"
	if got := computeJA4(hello); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
