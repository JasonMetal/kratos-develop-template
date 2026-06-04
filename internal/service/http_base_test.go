package service

import "testing"

func TestListenAddrToHTTPBase(t *testing.T) {
	tests := []struct {
		addr string
		want string
	}{
		{"0.0.0.0:8989", "http://127.0.0.1:8989"},
		{"127.0.0.1:8989", "http://127.0.0.1:8989"},
		{"", "http://127.0.0.1:8989"},
		{"invalid", "http://127.0.0.1:8989"},
	}
	for _, tt := range tests {
		if got := listenAddrToHTTPBase(tt.addr); got != tt.want {
			t.Fatalf("listenAddrToHTTPBase(%q) = %q, want %q", tt.addr, got, tt.want)
		}
	}
}
