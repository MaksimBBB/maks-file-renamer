package renamer

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/MaksimBBB/maks-file-renamer/model"
)

func ProcessFiles(paths []string, rule model.Rule) []model.RenameResult {
	results := make([]model.RenameResult, 0, len(paths))

	for _, p := range paths {
		oldBase := filepath.Base(p)
		dir := filepath.Dir(p)
		newBase, rerr := applyRule(oldBase, rule)
		if rerr != nil {
			results = append(results, model.RenameResult{OldPath: p, NewPath: filepath.Join(dir, newBase), Error: rerr})
			continue
		}
		newPath := filepath.Join(dir, newBase)
		if oldBase == newBase {
			results = append(results, model.RenameResult{OldPath: p, NewPath: newPath, Error: nil})
			continue
		}
		if err := os.Rename(p, newPath); err != nil {
			results = append(results, model.RenameResult{OldPath: p, NewPath: newPath, Error: err})
		} else {
			results = append(results, model.RenameResult{OldPath: p, NewPath: newPath, Error: nil})
		}
	}
	return results
}

func applyRule(base string, rule model.Rule) (string, error) {
	ext := filepath.Ext(base)
	name := strings.TrimSuffix(base, ext)

	switch rule.Type {
	case "prefix":
		return rule.Value + base, nil
	case "suffix":
		return name + rule.Value + ext, nil
	case "replace":
		parts := strings.SplitN(rule.Value, "=>", 2)
		if len(parts) != 2 {
			return "", errors.New("Неправильний формат для replace")
		}
		old := parts[0]
		new := parts[1]
		return strings.ReplaceAll(base, old, new), nil
	case "extension":
		newExt := rule.Value
		if newExt == "" {
			return "", errors.New("Порожнє розширення")
		}
		if !strings.HasPrefix(newExt, ".") {
			newExt = "." + newExt
		}
		return name + newExt, nil
	case "lowercase":
		return strings.ToLower(base), nil
	case "uppercase":
		return strings.ToUpper(base), nil
	default:
		return "", fmt.Errorf("Невідома дія: %s", rule.Type)
	}
}
