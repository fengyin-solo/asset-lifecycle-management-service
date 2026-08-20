package flowmodel

import "fmt"

// TransferEvent is the unit published to the external system for one transfer.
//
// Key is the idempotency key: it is stable across retries for the same
// transfer, so a lost acknowledgement can be recovered by re-publishing
// without the external side ever observing the transfer more than once.
type TransferEvent struct {
	TransferID string
	Key        string
}

func NewTransferEvent(transferID string) TransferEvent {
	return TransferEvent{
		TransferID: transferID,
		Key:        fmt.Sprintf("transfer:%s", transferID),
	}
}
