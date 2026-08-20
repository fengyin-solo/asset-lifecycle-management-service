package flowmodel

import "fmt"

type PolicyConfig struct {
	Rules map[string]bool
}

type Validator interface {
	Validate(string) error
}

type RuleValidator struct {
	Allowed map[string]bool
}

func (v *RuleValidator) Validate(status string) error {
	if v == nil {
		return nil
	}
	if !v.Allowed[status] {
		return fmt.Errorf("status %s is not allowed", status)
	}
	return nil
}
