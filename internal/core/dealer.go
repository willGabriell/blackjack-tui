package core

// ShouldDealerDraw reports whether the dealer must take another card.
//
// v1 rule: the dealer stands on any 17, hard or soft. This is the simpler
// and more common house rule and avoids an extra branch in the animation
// logic later. If "hits on soft 17" is wanted instead, this is a one line
// change isolated to this function:
//
//	return h.Value() < 17 || (h.Value() == 17 && h.IsSoft())
func ShouldDealerDraw(h *Hand) bool {
	return h.Value() < 17
}
