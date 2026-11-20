package bot

import (
	"regexp"
	"strings"
	"unicode"
)

// Match standalone promotional domains, including dots spaced to evade filters.
// Requiring the entire message avoids treating ordinary domain discussion as spam.
var cjkDomainPattern = regexp.MustCompile(`(?i)^(?:https?://)?([\p{Han}a-z0-9-]+(?:\s*[.。．]\s*[\p{Han}a-z0-9-]+)*)\s*[.。．]\s*(?:cc|com|net|org|xyz|top|vip|info|online|site|club|shop|live|me|tv|io|app|co|biz|link|click)(?:[/?#][^\s]*)?$`)

func cjkDomainSpam(text string) bool {
	match := cjkDomainPattern.FindStringSubmatch(strings.TrimSpace(text))
	if match == nil {
		return false
	}
	for _, r := range match[1] {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}
