package flowmodel

type InventorySnapshot struct {
	Quantity *int
}

func (s InventorySnapshot) Clone() InventorySnapshot {
	if s.Quantity == nil {
		return InventorySnapshot{}
	}
	return InventorySnapshot{Quantity: s.Quantity}
}
