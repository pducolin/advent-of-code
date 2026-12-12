package cmd

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

const lastDay = 25

// Template copied into every new day folder.
// Go files are stored with a .tmpl suffix so they are not compiled as part of this package.
//
//go:embed template
var embeddedTemplate embed.FS

var newCmd = &cobra.Command{
	Use:   "new",
	Short: "Create the boilerplate for an Advent of Code day",
	Long: `Create <year>/day_<DD> at the repository root from a template.
Day defaults to today (only during December 1-25), year defaults to the current year.`,
	Example: `  go run ./aoc new
  go run ./aoc new --day 3
  go run ./aoc new -d 3 -y 2024`,
	Args: cobra.NoArgs,
	RunE: runNew,
}

func init() {
	newCmd.Flags().IntP("day", "d", 0, "day of the puzzle, between 1 and 25 (default today)")
	newCmd.Flags().IntP("year", "y", 0, "4 digits year of the puzzle (default current year)")
	rootCmd.AddCommand(newCmd)
}

func runNew(cmd *cobra.Command, _ []string) error {
	day, _ := cmd.Flags().GetInt("day")
	year, _ := cmd.Flags().GetInt("year")

	day, year, err := resolveDate(time.Now(), day, year)
	if err != nil {
		return err
	}
	// Arguments are valid: don't print usage for errors past this point.
	cmd.SilenceUsage = true

	root, err := findModuleRoot()
	if err != nil {
		return err
	}

	dir, err := createDay(root, year, day)
	if err != nil {
		return err
	}

	fmt.Fprintf(cmd.OutOrStdout(), "🎄 It's AoC %d day %02d, get ready to code 👩‍💻...\n%s\n", year, day, dir)
	return nil
}

// resolveDate fills in defaults (0 means unset) and validates day and year.
func resolveDate(now time.Time, day, year int) (int, int, error) {
	if day == 0 {
		if now.Month() != time.December || now.Day() > lastDay {
			return 0, 0, errors.New("it's not AoC time, pass --day to pick a day")
		}
		day = now.Day()
	}
	if day < 1 || day > lastDay {
		return 0, 0, fmt.Errorf("day must be between 1 and %d, got %d", lastDay, day)
	}

	if year == 0 {
		year = now.Year()
	}
	if year < 1000 || year > 9999 {
		return 0, 0, fmt.Errorf("year must be a 4 digits number, got %d", year)
	}

	return day, year, nil
}

// findModuleRoot walks up from the working directory to the folder holding go.mod.
func findModuleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("go.mod not found, run this from inside the repository")
		}
		dir = parent
	}
}

// createDay copies the template into <root>/<year>/day_<DD> and returns that path.
func createDay(root string, year, day int) (string, error) {
	yearDir := filepath.Join(root, strconv.Itoa(year))
	dst := filepath.Join(yearDir, fmt.Sprintf("day_%02d", day))

	if _, err := os.Stat(dst); err == nil {
		return "", fmt.Errorf("🎄 day %02d of %d already created 😲", day, year)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}

	src, err := fs.Sub(embeddedTemplate, "template")
	if err != nil {
		return "", err
	}
	if err := copyFS(src, dst); err != nil {
		return "", err
	}
	return dst, nil
}

func copyFS(src fs.FS, dst string) error {
	return fs.WalkDir(src, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(dst, strings.TrimSuffix(path, ".tmpl"))
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := fs.ReadFile(src, path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}
