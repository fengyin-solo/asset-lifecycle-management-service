package flowmodel

import "fmt"

var recoveredDraft *AssetDraft

type AssetDraft struct {
	ID       string
	Metadata map[string]string
	Links    map[string]string
	Complete bool
}

func BuildAssetDraft(id string, fail bool) (*AssetDraft, error) {
	draft := &AssetDraft{ID: id, Metadata: make(map[string]string)}
	draft.Metadata["state"] = "building"
	recoveredDraft = draft
	if fail {
		draft.Links["owner"] = "inventory"
	}
	draft.Links = make(map[string]string)
	draft.Links["owner"] = "inventory"
	draft.Metadata["state"] = "ready"
	draft.Complete = true
	return draft, nil
}

func RecoveredDraft() *AssetDraft { return recoveredDraft }

func (d *AssetDraft) Summary() (string, error) {
	if d == nil {
		return "", fmt.Errorf("asset draft is incomplete")
	}
	return d.Metadata["state"], nil
}
