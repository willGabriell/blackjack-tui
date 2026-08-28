package core

import "testing"

func TestNewDeckHas52UniqueCards(t *testing.T) {
	d := NewDeck()
	if got := d.Remaining(); got != 52 {
		t.Fatalf("Remaining() = %d, want 52", got)
	}
	seen := make(map[Card]bool, 52)
	for _, c := range d.cards {
		if seen[c] {
			t.Fatalf("duplicate card %v", c)
		}
		seen[c] = true
	}
	if len(seen) != 52 {
		t.Fatalf("got %d unique cards, want 52", len(seen))
	}
}

func TestShufflePreservesCardsAndChangesOrder(t *testing.T) {
	d := NewDeck()
	original := make([]Card, len(d.cards))
	copy(original, d.cards)

	changed := false
	for i := 0; i < 10 && !changed; i++ {
		d.Shuffle()
		for j := range d.cards {
			if d.cards[j] != original[j] {
				changed = true
				break
			}
		}
	}
	if !changed {
		t.Fatal("Shuffle() did not change card order after 10 attempts")
	}

	if got := d.Remaining(); got != 52 {
		t.Fatalf("Remaining() after shuffle = %d, want 52", got)
	}
	seen := make(map[Card]bool, 52)
	for _, c := range d.cards {
		seen[c] = true
	}
	if len(seen) != 52 {
		t.Fatalf("got %d unique cards after shuffle, want 52", len(seen))
	}
}

func TestDrawReducesRemainingAndReturnsFalseWhenEmpty(t *testing.T) {
	d := NewDeck()
	before := d.Remaining()

	c, ok := d.Draw()
	if !ok {
		t.Fatal("Draw() ok = false on non-empty deck")
	}
	if got := d.Remaining(); got != before-1 {
		t.Fatalf("Remaining() after draw = %d, want %d", got, before-1)
	}
	_ = c

	for d.Remaining() > 0 {
		if _, ok := d.Draw(); !ok {
			t.Fatal("Draw() ok = false before deck was empty")
		}
	}

	if _, ok := d.Draw(); ok {
		t.Fatal("Draw() ok = true on empty deck")
	}
	if got := d.Remaining(); got != 0 {
		t.Fatalf("Remaining() on empty deck = %d, want 0", got)
	}
}
