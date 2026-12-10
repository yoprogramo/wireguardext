package main

import (
	"encoding/base64"
	"net/netip"
	"reflect"
	"testing"
)

func TestBuildConfigurationAllowedIPs(t *testing.T) {
	key := base64.StdEncoding.EncodeToString(make([]byte, 32))
	tests := []struct {
		name, input string
		want        []netip.Prefix
		invalid     bool
	}{
		{"default", "", []netip.Prefix{netip.MustParsePrefix("0.0.0.0/0")}, false},
		{"single", "10.0.0.0/8", []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}, false},
		{"dual stack", " 0.0.0.0/0, ::/0 ", []netip.Prefix{netip.MustParsePrefix("0.0.0.0/0"), netip.MustParsePrefix("::/0")}, false},
		{"invalid prefix", "0.0.0.0/0, ::/129", nil, true},
		{"empty entry", "0.0.0.0/0,", nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &Profile{Interface: InterfaceConfig{PrivateKey: key, Address: "10.0.0.2/32"}, Peer: PeerConfig{PublicKey: key, Endpoint: "127.0.0.1:51820", AllowedIPs: tt.input}}
			conf, err := buildConfiguration(p, 0)
			if tt.invalid {
				if err == nil {
					t.Fatal("se esperaba un error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := conf.Device.Peers[0].AllowedIPs; !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("AllowedIPs = %v; se esperaba %v", got, tt.want)
			}
		})
	}
}

func TestBuildConfigurationAddresses(t *testing.T) {
	key := base64.StdEncoding.EncodeToString(make([]byte, 32))
	tests := []struct {
		name, input string
		want        []netip.Addr
		invalid     bool
	}{
		{"IPv4", "10.0.0.2/32", []netip.Addr{netip.MustParseAddr("10.0.0.2")}, false},
		{"IPv6", "fd00::2/128", []netip.Addr{netip.MustParseAddr("fd00::2")}, false},
		{"dual stack", " 10.0.0.2/32, fd00::2/128 ", []netip.Addr{netip.MustParseAddr("10.0.0.2"), netip.MustParseAddr("fd00::2")}, false},
		{"invalid prefix", "10.0.0.2/32, fd00::2/129", nil, true},
		{"empty entry", "10.0.0.2/32,", nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &Profile{Interface: InterfaceConfig{PrivateKey: key, Address: tt.input}, Peer: PeerConfig{PublicKey: key, Endpoint: "127.0.0.1:51820"}}
			conf, err := buildConfiguration(p, 0)
			if tt.invalid {
				if err == nil {
					t.Fatal("se esperaba un error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := conf.Device.Endpoint; !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("direcciones = %v; se esperaba %v", got, tt.want)
			}
			wantStrategy := "ipv4"
			if tt.name == "IPv6" {
				wantStrategy = "ipv6"
			}
			if got := conf.Resolve.ResolveStrategy; got != wantStrategy {
				t.Fatalf("estrategia DNS = %s; se esperaba %s", got, wantStrategy)
			}
		})
	}
}
