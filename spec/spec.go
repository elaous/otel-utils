// Package spec holds the values every language port shares.
package spec

import (
	_ "embed"
	"encoding/json"
)

//go:embed values.json
var raw []byte

// Values are the fixed lists and limits.
var Values = func() (v struct {
	MaxInput   int      `json:"maxInput"`
	MaxText    int      `json:"maxText"`
	Currencies []string `json:"currencies"`
	Symbols    []string `json:"symbols"`
	Languages  []string `json:"languages"`
	Regions    []string `json:"regions"`
	KeepAfter  []string `json:"keepAfter"`
	Vocabulary []string `json:"vocabulary"`
	HomeDirs   []string `json:"homeFolders"`
}) {
	if err := json.Unmarshal(raw, &v); err != nil {
		panic(err)
	}
	return v
}()
