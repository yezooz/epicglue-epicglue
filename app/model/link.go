package model

type Links struct {
	Default  string  `json:"default"`
	Internal *string `json:"internal,default,omitempty"`
	External *string `json:"external,default,omitempty"`
}
