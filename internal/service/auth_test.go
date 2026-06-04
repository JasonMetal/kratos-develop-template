package service

import "testing"

func TestAuthService_BuildVerifyURL(t *testing.T) {
	svc := &AuthService{httpBase: listenAddrToHTTPBase("0.0.0.0:8989")}
	got := svc.BuildVerifyURLForTest("", "foo bar")
	want := "http://127.0.0.1:8989/auth/foo%20bar/xxx"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	got = svc.BuildVerifyURLForTest("api", "tok")
	want = "http://127.0.0.1:8989/api/auth/tok/xxx"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}
