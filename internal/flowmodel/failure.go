package flowmodel

import "fmt"

type RejectError struct{ Reason string }

func (e *RejectError) Error() string { return "rejected: " + e.Reason }

type TemporaryError struct{ Reason string }

func (e *TemporaryError) Error() string { return "temporary: " + e.Reason }

func NormalizeFailure(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("asset operation failed: %v", err)
}
