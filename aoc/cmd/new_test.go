package cmd

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolveDate(t *testing.T) {
	december := time.Date(2026, time.December, 11, 0, 0, 0, 0, time.UTC)
	afterXmas := time.Date(2026, time.December, 26, 0, 0, 0, 0, time.UTC)
	june := time.Date(2026, time.June, 3, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		now       time.Time
		day, year int
		wantDay   int
		wantYear  int
		wantErr   bool
	}{
		{name: "defaults in december", now: december, wantDay: 11, wantYear: 2026},
		{name: "explicit day and year", now: june, day: 3, year: 2024, wantDay: 3, wantYear: 2024},
		{name: "explicit day defaults year", now: june, day: 25, wantDay: 25, wantYear: 2026},
		{name: "no day outside december", now: june, wantErr: true},
		{name: "no day after xmas", now: afterXmas, wantErr: true},
		{name: "day too big", now: december, day: 26, wantErr: true},
		{name: "day negative", now: december, day: -1, wantErr: true},
		{name: "year too short", now: december, year: 999, wantErr: true},
		{name: "year too long", now: december, year: 20260, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			day, year, err := resolveDate(tt.now, tt.day, tt.year)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantDay, day)
			assert.Equal(t, tt.wantYear, year)
		})
	}
}

func TestCreateDay(t *testing.T) {
	root := t.TempDir()

	dir, err := createDay(root, 2030, 4)
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(root, "2030", "day_04"), dir)
	for _, f := range []string{"main.go", "main_test.go", "input.txt", "README.md"} {
		assert.FileExists(t, filepath.Join(dir, f))
	}

	_, err = createDay(root, 2030, 4)
	assert.ErrorContains(t, err, "already created")
}
