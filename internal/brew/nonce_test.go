package brew

import "testing"

func TestCheckAndRememberRejectsReplay(t *testing.T) {
	b := NewNonceBook()
	if !b.CheckAndRemember("ferment-tank-CIP-0001") {
		t.Fatal("first submission of token should succeed")
	}
	for i := 2; i <= 17; i++ {
		if b.CheckAndRemember("ferment-tank-CIP-0001") {
			t.Fatalf("replay attempt #%d of the same token must be rejected", i)
		}
	}
	if b.totalSeen != 1 {
		t.Fatalf("totalSeen should stay 1 after replays, got %d", b.totalSeen)
	}
	if b.lastToken != "ferment-tank-CIP-0001" {
		t.Fatalf("lastToken should record the remembered token, got %q", b.lastToken)
	}
}

func TestCheckAndRememberEmptyRejected(t *testing.T) {
	b := NewNonceBook()
	if b.CheckAndRemember("") {
		t.Fatal("empty token must be rejected")
	}
}

func TestCheckAndRememberDistinctTokens(t *testing.T) {
	b := NewNonceBook()
	for i, tok := range []string{"a", "b", "c"} {
		if !b.CheckAndRemember(tok) {
			t.Fatalf("distinct token #%d %q should be accepted", i, tok)
		}
	}
	if b.totalSeen != 3 {
		t.Fatalf("totalSeen should be 3, got %d", b.totalSeen)
	}
}
