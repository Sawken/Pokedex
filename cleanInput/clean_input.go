package cleanInput

import (
	"strings"
)

func CleanInput(text string) []string {
	trimmed := strings.TrimSpace(text);
	splitted := strings.Fields(trimmed);
	return splitted;
}
