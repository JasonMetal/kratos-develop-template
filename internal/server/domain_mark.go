package server

import "strings"

// domainMarkEnabled reports whether auth/RSA should only be mounted under /{domain_mark}/.
func domainMarkEnabled(domainMark string) bool {
	return strings.Trim(strings.TrimSpace(domainMark), "/") != ""
}
