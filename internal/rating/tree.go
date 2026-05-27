package rating

import "sort"

// BuildReplyTree assembles flat replies into top-level nodes with nested children.
func BuildReplyTree(flat []RatingReply) []RatingReply {
	if len(flat) == 0 {
		return nil
	}
	slots := make([]RatingReply, len(flat))
	copy(slots, flat)
	for i := range slots {
		slots[i].Children = nil
	}
	byID := make(map[string]int, len(slots))
	for i := range slots {
		byID[slots[i].ReplyID] = i
	}

	rootIdx := make([]int, 0)
	childLinks := make(map[int][]int)
	for i := range slots {
		parentID := slots[i].ParentReplyID
		if parentID == "" {
			rootIdx = append(rootIdx, i)
			continue
		}
		pi, ok := byID[parentID]
		if !ok {
			rootIdx = append(rootIdx, i)
			continue
		}
		childLinks[pi] = append(childLinks[pi], i)
	}

	var build func(int) RatingReply
	build = func(i int) RatingReply {
		r := slots[i]
		for _, ci := range childLinks[i] {
			r.Children = append(r.Children, build(ci))
		}
		sort.Slice(r.Children, func(a, b int) bool {
			return r.Children[a].CreatedAt.Before(r.Children[b].CreatedAt)
		})
		return r
	}

	roots := make([]RatingReply, 0, len(rootIdx))
	for _, i := range rootIdx {
		roots = append(roots, build(i))
	}
	sort.Slice(roots, func(a, b int) bool {
		return roots[a].CreatedAt.Before(roots[b].CreatedAt)
	})
	return roots
}
