package flowmodel

import "fmt"

type TransferEvent struct {
	TransferID string
	Attempt    int
	Key        string
}

func NewTransferEvent(transferID string, attempt int) TransferEvent {
	return TransferEvent{
		TransferID: transferID,
		Attempt:    attempt,
		Key:        fmt.Sprintf("transfer:%s:attempt:%d", transferID, attempt),
	}
}
