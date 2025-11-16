package model

type Rule struct {
	Type  string
	Value string
}
type RenameResult struct {
	OldPath string
	NewPath string
	Error   error
}
