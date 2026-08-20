package flowworker

import "assetmgmt/internal/flowstore"

type InventoryWriter struct{ store *flowstore.InventoryStore }

func NewInventoryWriter(store *flowstore.InventoryStore) *InventoryWriter {
	return &InventoryWriter{store: store}
}

func (w *InventoryWriter) Replace(quantity int) {
	w.store.Set(quantity)
}

func (w *InventoryWriter) RewriteMany(count int) {
	for i := 0; i < count; i++ {
		w.store.Set(i)
	}
}
