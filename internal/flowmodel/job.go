package flowmodel

// terminalSuccess reports whether a state is a successful terminal
// state. Once a job reaches such a state it must not be reverted by a
// stale (older) message arriving out of order.
func terminalSuccess(state string) bool {
	return state == "succeeded"
}

type RetryJob struct {
	ID      string
	Version int
	State   string
}

// CanReplace reports whether candidate is allowed to overwrite current.
//
// Two invariants are enforced:
//   - A successful terminal state is protected: a non-terminal (e.g.
//     "processing") or otherwise stale message can never regress it.
//   - Messages are ordered by Version; an older message may not
//     overwrite a newer one (defends against late callbacks).
func (candidate RetryJob) CanReplace(current RetryJob) bool {
	if terminalSuccess(current.State) && !terminalSuccess(candidate.State) {
		return false
	}
	if candidate.Version < current.Version {
		return false
	}
	return true
}

func (j RetryJob) Clone() RetryJob {
	return j
}
