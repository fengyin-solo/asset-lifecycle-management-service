package flowapi

import (
	"testing"

	"assetmgmt/internal/flowmodel"
	"assetmgmt/internal/flowservice"
	"assetmgmt/internal/flowstore"
)

func TestRetryClassificationAndTransactionOutcome(t *testing.T) {
	rejectedLedger := flowstore.NewLedger(&flowmodel.RejectError{Reason: "retired asset"}, nil)
	rejectedStatus := NewRetryGateway(flowservice.NewRetryService(rejectedLedger)).Register("asset-A")
	rejectCalls, rejectWrites := rejectedLedger.Counts()
	if rejectedStatus != 409 {
		t.Errorf("business rejection mapped to status %d", rejectedStatus)
	}
	if rejectCalls != 1 || rejectWrites != 0 {
		t.Errorf("business rejection retried or committed: calls=%d writes=%d", rejectCalls, rejectWrites)
	}

	temporaryLedger := flowstore.NewLedger(&flowmodel.TemporaryError{Reason: "supplier timeout"}, nil)
	temporaryStatus := NewRetryGateway(flowservice.NewRetryService(temporaryLedger)).Register("asset-B")
	tempCalls, tempWrites := temporaryLedger.Counts()
	if temporaryStatus != 201 {
		t.Errorf("successful retry still reported status %d", temporaryStatus)
	}
	if tempCalls != 2 || tempWrites != 1 {
		t.Errorf("retry transaction counts changed: calls=%d writes=%d", tempCalls, tempWrites)
	}
}
