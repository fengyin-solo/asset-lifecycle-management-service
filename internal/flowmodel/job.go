package flowmodel

type RetryJob struct {
	ID      string
	Version int
	State   string
}

func (candidate RetryJob) CanReplace(current RetryJob) bool {
	return true
}

func (j RetryJob) Clone() RetryJob {
	return j
}
