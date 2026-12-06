// SPDX-FileCopyrightText: 2026 The Pion community <https://pion.ly>
// SPDX-License-Identifier: MIT

package stun

import (
	"io"
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMappedAddress(t *testing.T) {
	msg := new(Message)
	addr := &MappedAddress{
		IP:   net.ParseIP("122.12.34.5"),
		Port: 5412,
	}
	assert.Equal(t, "122.12.34.5:5412", addr.String(), "bad string")
	t.Run("Bad length", func(t *testing.T) {
		badAddr := &MappedAddress{
			IP: net.IP{1, 2, 3},
		}
		assert.Error(t, badAddr.AddTo(msg), "should error")
	})
	t.Run("AddTo", func(t *testing.T) {
		assert.NoError(t, addr.AddTo(msg))
		t.Run("GetFrom", func(t *testing.T) {
			got := new(MappedAddress)
			assert.NoError(t, got.GetFrom(msg))
			assert.True(t, got.IP.Equal(addr.IP), "got bad IP: %v", got.IP)
			t.Run("Not found", func(t *testing.T) {
				message := new(Message)
				assert.ErrorIs(t, got.GetFrom(message), ErrAttributeNotFound, "should be not found")
			})
			t.Run("Bad family", func(t *testing.T) {
				message := new(Message)
				assert.NoError(t, addr.AddTo(message))
				v, ok := message.Attributes.Get(AttrMappedAddress)
				assert.True(t, ok)
				v.Value[1] = 32
				assert.Error(t, got.GetFrom(message), "should error")
			})
			t.Run("NonZeroReservedBits", func(t *testing.T) {
				// RFC 5389 Section 15.1 / RFC 8489 Section 14.1:
				// The first 8 bits of MAPPED-ADDRESS MUST be ignored by receivers.
				for _, tc := range []struct {
					name string
					ip   net.IP
				}{
					{"IPv4", net.ParseIP("122.12.34.5")},
					{"IPv6", net.ParseIP("2001:db8::1")},
				} {
					t.Run(tc.name, func(t *testing.T) {
						want := &MappedAddress{IP: tc.ip, Port: 5412}
						message := new(Message)
						assert.NoError(t, want.AddTo(message))
						v, ok := message.Attributes.Get(AttrMappedAddress)
						assert.True(t, ok)
						assert.Equal(t, byte(0), v.Value[0])
						v.Value[0] = 0xab
						decoded := new(MappedAddress)
						assert.NoError(t, decoded.GetFrom(message))
						assert.Truef(t, decoded.IP.Equal(want.IP), "got bad IP: %v", decoded.IP)
						assert.Equal(t, want.Port, decoded.Port)
					})
				}
			})
			t.Run("Bad length", func(t *testing.T) {
				message := new(Message)
				message.Add(AttrMappedAddress, []byte{1, 2, 3})
				assert.ErrorIs(t, got.GetFrom(message), io.ErrUnexpectedEOF)
			})
		})
	})
}

func TestMappedAddressV6(t *testing.T) { //nolint:dupl
	m := new(Message)
	addr := &MappedAddress{
		IP:   net.ParseIP("::"),
		Port: 5412,
	}
	t.Run("AddTo", func(t *testing.T) {
		assert.NoError(t, addr.AddTo(m))
		t.Run("GetFrom", func(t *testing.T) {
			got := new(MappedAddress)
			assert.NoError(t, got.GetFrom(m))
			assert.True(t, got.IP.Equal(addr.IP), "got bad IP: %v", got.IP)
			t.Run("Not found", func(t *testing.T) {
				message := new(Message)
				assert.ErrorIs(t, got.GetFrom(message), ErrAttributeNotFound, "should be not found")
			})
		})
	})
}

func TestAlternateServer(t *testing.T) { //nolint:dupl
	m := new(Message)
	addr := &AlternateServer{
		IP:   net.ParseIP("122.12.34.5"),
		Port: 5412,
	}
	t.Run("AddTo", func(t *testing.T) {
		assert.NoError(t, addr.AddTo(m))
		t.Run("GetFrom", func(t *testing.T) {
			got := new(AlternateServer)
			assert.NoError(t, got.GetFrom(m))
			assert.True(t, got.IP.Equal(addr.IP), "got bad IP: %v", got.IP)
			t.Run("Not found", func(t *testing.T) {
				message := new(Message)
				assert.ErrorIs(t, got.GetFrom(message), ErrAttributeNotFound, "should be not found")
			})
		})
	})
}

func TestOtherAddress(t *testing.T) { //nolint:dupl
	m := new(Message)
	addr := &OtherAddress{
		IP:   net.ParseIP("122.12.34.5"),
		Port: 5412,
	}
	t.Run("AddTo", func(t *testing.T) {
		assert.NoError(t, addr.AddTo(m))
		t.Run("GetFrom", func(t *testing.T) {
			got := new(OtherAddress)
			assert.NoError(t, got.GetFrom(m))
			assert.True(t, got.IP.Equal(addr.IP), "got bad IP: %v", got.IP)
			t.Run("Not found", func(t *testing.T) {
				message := new(Message)
				assert.ErrorIs(t, got.GetFrom(message), ErrAttributeNotFound, "should be not found")
			})
		})
	})
}

func BenchmarkMappedAddress_AddTo(b *testing.B) {
	m := new(Message)
	b.ReportAllocs()
	addr := &MappedAddress{
		IP:   net.ParseIP("122.12.34.5"),
		Port: 5412,
	}
	for i := 0; i < b.N; i++ {
		if err := addr.AddTo(m); err != nil {
			b.Fatal(err)
		}
		m.Reset()
	}
}

func BenchmarkAlternateServer_AddTo(b *testing.B) {
	m := new(Message)
	b.ReportAllocs()
	addr := &AlternateServer{
		IP:   net.ParseIP("122.12.34.5"),
		Port: 5412,
	}
	for i := 0; i < b.N; i++ {
		if err := addr.AddTo(m); err != nil {
			b.Fatal(err)
		}
		m.Reset()
	}
}
