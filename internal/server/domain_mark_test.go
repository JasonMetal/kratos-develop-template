package server

import "testing"

func TestDomainMarkEnabled(t *testing.T) {
	if domainMarkEnabled("") {
		t.Fatal("empty mark should be disabled")
	}
	if domainMarkEnabled("  ") {
		t.Fatal("whitespace mark should be disabled")
	}
	if !domainMarkEnabled("api") {
		t.Fatal("api mark should be enabled")
	}
	if !domainMarkEnabled("/v1/") {
		t.Fatal("trimmed mark should be enabled")
	}
}
