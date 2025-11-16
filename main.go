package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/MaksimBBB/maks-file-renamer/config"
	"github.com/MaksimBBB/maks-file-renamer/model"
	"github.com/MaksimBBB/maks-file-renamer/renamer"
)

func main() {
	fmt.Println("=== File Renamer v1.0 ===")

	reader := bufio.NewReader(os.Stdin)

	fmt.Print("\nВкажіть директорію для перейменування (наприклад, ./test_files/): \n> ")
	dir, _ := reader.ReadString('\n')
	dir = strings.TrimSpace(dir)
	if dir == "" {
		dir = "./test_files/"
	}

	fmt.Print("\nВкажіть шаблон файлів (наприклад, *.jpg): \n> ")
	pattern, _ := reader.ReadString('\n')
	pattern = strings.TrimSpace(pattern)
	if pattern == "" {
		pattern = "*.*"
	}

	fmt.Print("\nОберіть дію (prefix, suffix, replace, extension, lowercase, uppercase): \n> ")
	ruleType, _ := reader.ReadString('\n')
	ruleType = strings.TrimSpace(ruleType)

	value := ""
	if ruleType == "prefix" || ruleType == "suffix" || ruleType == "replace" || ruleType == "extension" {
		prompt := "\nВведіть значення для правила:\n> "
		if ruleType == "prefix" {
			prompt = "\nВведіть значення для додавання як префікс:\n> "
		} else if ruleType == "suffix" {
			prompt = "\nВведіть значення для додавання як суфікс:\n> "
		} else if ruleType == "replace" {
			prompt = "\nВведіть підрядок для пошуку та заміни (наприклад, IMG_=>PIC_):\n> "
		} else if ruleType == "extension" {
			prompt = "\nВведіть нове розширення (наприклад, jpg або png):\n> "
		}
		fmt.Print(prompt)
		valRaw, _ := reader.ReadString('\n')
		value = strings.TrimSpace(valRaw)
	}

	cfg := config.NewConfig(dir, pattern, model.Rule{Type: ruleType, Value: value})

	files := []string{}
	err := filepath.Walk(cfg.Dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			return nil
		}
		base := filepath.Base(path)
		match, Err := filepath.Match(cfg.Pattern, base)
		if Err != nil {
			return Err
		}
		if match {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		fmt.Printf("Помилка під час сканування директорії: %v", err)
	}

	fmt.Printf("\n🔍 Знайдено файлів: %d\n\n", len(files))
	if len(files) == 0 {
		fmt.Println("Немає файлів на обробку. Вихід.")
		return
	}

	results := renamer.ProcessFiles(files, cfg.Rule)

	for _, r := range results {
		oldName := filepath.Base(r.OldPath)
		newName := filepath.Base(r.NewPath)
		if r.Error != nil {
			fmt.Printf("%s => %s  (error: %v)\n", oldName, newName, r.Error)
		} else {
			fmt.Printf("%s => %s\n", oldName, newName)
		}
	}

	successCount := 0
	for _, r := range results {
		if r.Error == nil {
			successCount++
		}
	}

	fmt.Printf("\n✅ Успішно перейменовано: %d файли\n", successCount)

}
