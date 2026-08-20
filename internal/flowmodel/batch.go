package flowmodel

// Batch is an immutable handoff unit once it crosses a layer boundary.
type Batch struct {
	ID    string
	Items []string
}

func (b Batch) Clone() Batch {
	return Batch{ID: b.ID, Items: b.Items}
}
