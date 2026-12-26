package main

import (
	"testing"

	"github.com/fitter/svc/internal/db"
)

func TestSkipReason(t *testing.T) {
	cases := []struct {
		name string
		u    db.User
		want string
	}{
		{"active with token", db.User{Status: "approved", RefreshToken: "r"}, ""},
		{"pending with token", db.User{Status: "pending", RefreshToken: "r"}, ""},
		{"banned", db.User{Status: "banned", RefreshToken: "r"}, "banned"},
		{"blank token", db.User{Status: "approved"}, "no refresh token"},
	}
	for _, c := range cases {
		if got := skipReason(c.u); got != c.want {
			t.Errorf("%s: got %q want %q", c.name, got, c.want)
		}
	}
}
