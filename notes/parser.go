package notes

import (
	"bufio"
	"os"
	"strings"
	"unicode"
)

type NoteStats struct {
	WordCount      int
	TotalTasks     int
	CompletedTasks int
	PendingTasks   int
}

func ParseNoteStats(filePath string) (NoteStats, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return NoteStats{}, err
	}
	defer file.Close()

	stats := NoteStats{}
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		
		// Word count logic
		words := strings.FieldsFunc(line, func(c rune) bool {
			return !unicode.IsLetter(c) && !unicode.IsNumber(c)
		})
		stats.WordCount += len(words)

		// Task parsing logic
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "- [ ]") || strings.HasPrefix(trimmed, "* [ ]") {
			stats.TotalTasks++
			stats.PendingTasks++
		} else if strings.HasPrefix(trimmed, "- [x]") || strings.HasPrefix(trimmed, "* [x]") || strings.HasPrefix(trimmed, "- [X]") || strings.HasPrefix(trimmed, "* [X]") {
			stats.TotalTasks++
			stats.CompletedTasks++
		}
	}

	return stats, scanner.Err()
}
