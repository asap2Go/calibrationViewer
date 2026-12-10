package model

// searchIndex narrows a search down without looking at every entry. For
// every sequence of three bytes it lists the entries whose search text
// holds that sequence, in ascending order. A word of the query can only be
// in the entries that are listed for each of its sequences.
type searchIndex struct {
	lists map[uint32][]int32
}

func newSearchIndex() *searchIndex {
	return &searchIndex{lists: map[uint32][]int32{}}
}

func sequence(s string, i int) uint32 {
	return uint32(s[i])<<16 | uint32(s[i+1])<<8 | uint32(s[i+2])
}

// add enters the search text of entry n. Entries are added in ascending
// order.
func (x *searchIndex) add(n int, text string) {
	for i := 0; i+3 <= len(text); i++ {
		key := sequence(text, i)
		list := x.lists[key]
		if len(list) == 0 || list[len(list)-1] != int32(n) {
			x.lists[key] = append(list, int32(n))
		}
	}
}

// candidates returns the entries that can contain all the words: the
// shortest list of any of their sequences. Whether an entry really contains
// the words is left to the caller. The second result is false when no word
// has three bytes, so that the index says nothing.
func (x *searchIndex) candidates(words []string) ([]int32, bool) {
	var best []int32
	narrowed := false
	for _, w := range words {
		for i := 0; i+3 <= len(w); i++ {
			list := x.lists[sequence(w, i)]
			if len(list) == 0 {
				return nil, true
			}
			if !narrowed || len(list) < len(best) {
				best, narrowed = list, true
			}
		}
	}
	return best, narrowed
}
