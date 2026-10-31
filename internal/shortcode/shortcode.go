// Package shortcode turns database IDs into short codes and back (ADR 0003).
//
// An ID is scrambled with a keyed Feistel network, then written as a fixed
// 7-character base62 string. The scramble is a bijection, so codes never
// collide and Decode always recovers the ID.
//
// Every constant below is part of the public URL format. Changing any of them,
// or the key, breaks every short link already shared.
package shortcode

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
)

const (
	// Length is the number of characters in every code.
	Length = 7

	// MaxID is the number of distinct codes: 62^7. Valid IDs are 0 to MaxID-1.
	MaxID uint64 = 62 * 62 * 62 * 62 * 62 * 62 * 62

	alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

	// The Feistel network works on 42-bit numbers (2^42 is the smallest power
	// of two above MaxID), split into two 21-bit halves.
	halfBits = 21
	halfMask = 1<<halfBits - 1
	rounds   = 6

	minKeyLen = 16
)

// Encoder converts IDs to codes and back using a secret key.
type Encoder struct {
	roundKeys [rounds]uint64
}

// New returns an Encoder for key. The key must be at least 16 bytes.
func New(key []byte) (*Encoder, error) {
	if len(key) < minKeyLen {
		return nil, fmt.Errorf("shortcode: key must be at least %d bytes, got %d", minKeyLen, len(key))
	}
	var e Encoder
	for i := range e.roundKeys {
		sum := sha256.Sum256(append([]byte{byte(i)}, key...))
		e.roundKeys[i] = binary.BigEndian.Uint64(sum[:8])
	}
	return &e, nil
}

// Encode returns the code for id.
func (e *Encoder) Encode(id uint64) (string, error) {
	if id >= MaxID {
		return "", fmt.Errorf("shortcode: id %d out of range, max %d", id, MaxID-1)
	}
	// Cycle walking: the permutation covers 0 to 2^42-1, which is larger than
	// MaxID. Applying it again until the result fits keeps it a bijection on
	// 0 to MaxID-1.
	x := e.permute(id)
	for x >= MaxID {
		x = e.permute(x)
	}

	var buf [Length]byte
	for i := Length - 1; i >= 0; i-- {
		buf[i] = alphabet[x%62]
		x /= 62
	}
	return string(buf[:]), nil
}

// ErrInvalidCode reports a code that no ID could have produced.
var ErrInvalidCode = errors.New("shortcode: invalid code")

// Decode returns the id that code was made from.
func (e *Encoder) Decode(code string) (uint64, error) {
	if len(code) != Length {
		return 0, ErrInvalidCode
	}
	var x uint64
	for i := range Length {
		d := digit(code[i])
		if d < 0 {
			return 0, ErrInvalidCode
		}
		x = x*62 + uint64(d)
	}
	x = e.unpermute(x)
	for x >= MaxID {
		x = e.unpermute(x)
	}
	return x, nil
}

func digit(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'A' && c <= 'Z':
		return int(c-'A') + 10
	case c >= 'a' && c <= 'z':
		return int(c-'a') + 36
	}
	return -1
}

// permute runs the Feistel rounds forward. Each round replaces the left half
// with the right half, and the right half with left XOR f(right).
func (e *Encoder) permute(x uint64) uint64 {
	l, r := x>>halfBits, x&halfMask
	for i := range rounds {
		l, r = r, l^e.f(i, r)
	}
	return l<<halfBits | r
}

// unpermute runs the same rounds backward, undoing permute.
func (e *Encoder) unpermute(x uint64) uint64 {
	l, r := x>>halfBits, x&halfMask
	for i := rounds - 1; i >= 0; i-- {
		l, r = r^e.f(i, l), l
	}
	return l<<halfBits | r
}

// f is the round function: mix the half with the round key using the
// splitmix64 finalizer, which spreads every input bit across the output.
func (e *Encoder) f(round int, half uint64) uint64 {
	z := half ^ e.roundKeys[round]
	z = (z ^ z>>30) * 0xbf58476d1ce4e5b9
	z = (z ^ z>>27) * 0x94d049bb133111eb
	z ^= z >> 31
	return z & halfMask
}
