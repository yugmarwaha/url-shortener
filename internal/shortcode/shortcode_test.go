package shortcode

import (
	"math/rand/v2"
	"strings"
	"testing"
)

var testKey = []byte("test-key-0123456789abcdef")

func newTestEncoder(t *testing.T) *Encoder {
	t.Helper()
	enc, err := New(testKey)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return enc
}

func TestRoundTrip(t *testing.T) {
	enc := newTestEncoder(t)

	ids := []uint64{0, 1, 2, 61, 62, MaxID - 1}
	for i := uint64(3); i < 100_000; i++ {
		ids = append(ids, i)
	}
	r := rand.New(rand.NewPCG(1, 2))
	for range 100_000 {
		ids = append(ids, r.Uint64N(MaxID))
	}

	for _, id := range ids {
		code, err := enc.Encode(id)
		if err != nil {
			t.Fatalf("Encode(%d): %v", id, err)
		}
		got, err := enc.Decode(code)
		if err != nil {
			t.Fatalf("Decode(%q): %v", code, err)
		}
		if got != id {
			t.Fatalf("Decode(Encode(%d)) = %d via %q", id, got, code)
		}
	}
}

// Codes are a public contract: once shared, a code must always decode to the
// same ID. This pins exact outputs so any change to the format fails here.
func TestGoldenCodes(t *testing.T) {
	enc := newTestEncoder(t)
	golden := []struct {
		id   uint64
		code string
	}{
		{0, "UjkgERO"},
		{1, "TJtnPXf"},
		{2, "3WaHVpm"},
		{3, "gfHlj5m"},
		{1000, "KR0DklG"},
		{MaxID - 1, "iF1GxHg"},
	}
	for _, g := range golden {
		code, err := enc.Encode(g.id)
		if err != nil {
			t.Fatalf("Encode(%d): %v", g.id, err)
		}
		if code != g.code {
			t.Errorf("Encode(%d) = %q, want %q: the code format changed and would break existing links", g.id, code, g.code)
		}
	}
}

func TestNoCollisionsInFirstMillion(t *testing.T) {
	enc := newTestEncoder(t)
	seen := make(map[string]uint64, 1_000_000)
	for id := uint64(1); id <= 1_000_000; id++ {
		code, err := enc.Encode(id)
		if err != nil {
			t.Fatalf("Encode(%d): %v", id, err)
		}
		if prev, ok := seen[code]; ok {
			t.Fatalf("ids %d and %d both encode to %q", prev, id, code)
		}
		seen[code] = id
	}
}

func TestCodesAreSevenBase62Chars(t *testing.T) {
	enc := newTestEncoder(t)
	for _, id := range []uint64{0, 1, 62, 1_000_000, MaxID - 1} {
		code, err := enc.Encode(id)
		if err != nil {
			t.Fatalf("Encode(%d): %v", id, err)
		}
		if len(code) != Length {
			t.Errorf("Encode(%d) = %q, want length %d", id, code, Length)
		}
		for _, c := range code {
			if !strings.ContainsRune(alphabet, c) {
				t.Errorf("Encode(%d) = %q contains %q, not base62", id, code, c)
			}
		}
	}
}

// Consecutive IDs must not give similar codes, or links could be guessed.
// Random 7-char codes differ in about 6.9 positions on average.
func TestNeighborsLookUnrelated(t *testing.T) {
	enc := newTestEncoder(t)
	const n = 10_000
	diffs := 0
	prev, _ := enc.Encode(0)
	for id := uint64(1); id <= n; id++ {
		code, _ := enc.Encode(id)
		for i := range Length {
			if code[i] != prev[i] {
				diffs++
			}
		}
		prev = code
	}
	if avg := float64(diffs) / n; avg < 6 {
		t.Errorf("neighboring codes differ in %.2f positions on average, want at least 6", avg)
	}
}

func TestDifferentKeysGiveDifferentCodes(t *testing.T) {
	a := newTestEncoder(t)
	b, err := New([]byte("another-key-0123456789abc"))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	same := 0
	for id := uint64(1); id <= 1000; id++ {
		ca, _ := a.Encode(id)
		cb, _ := b.Encode(id)
		if ca == cb {
			same++
		}
	}
	if same > 0 {
		t.Errorf("%d of 1000 ids gave the same code under two keys", same)
	}
}

func TestEncodeRejectsIDOutOfRange(t *testing.T) {
	enc := newTestEncoder(t)
	if _, err := enc.Encode(MaxID); err == nil {
		t.Errorf("Encode(MaxID) succeeded, want error")
	}
}

func TestDecodeRejectsInvalidCodes(t *testing.T) {
	enc := newTestEncoder(t)
	for _, code := range []string{"", "abc", "abcdefgh", "abc-efg", "abc efg", "ábcdef"} {
		if _, err := enc.Decode(code); err == nil {
			t.Errorf("Decode(%q) succeeded, want error", code)
		}
	}
}

func TestNewRejectsShortKey(t *testing.T) {
	if _, err := New([]byte("too-short")); err == nil {
		t.Errorf("New with a 9-byte key succeeded, want error")
	}
}

func BenchmarkEncode(b *testing.B) {
	enc, _ := New(testKey)
	var id uint64
	for b.Loop() {
		id++
		enc.Encode(id)
	}
}

func BenchmarkDecode(b *testing.B) {
	enc, _ := New(testKey)
	code, _ := enc.Encode(123_456_789)
	for b.Loop() {
		enc.Decode(code)
	}
}
