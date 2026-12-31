package user

import (
	"os"
	"strings"
	"testing"
)

func TestPublicProfileMatchesQueryFile(t *testing.T) {
	data, err := os.ReadFile("../../db/query/account/user_profiles.sql")
	if err != nil {
		t.Fatal(err)
	}
	_, query, found := strings.Cut(string(data), "-- name: GetPublicProfile :one\n")
	query, _, ended := strings.Cut(query, ";")
	query = strings.ReplaceAll(query, "sqlc.arg(username)", "$1")
	if !found || !ended || strings.TrimSpace(query) != strings.TrimSpace(getPublicProfile) {
		t.Fatalf("getPublicProfile differs from db/query:\n%s", query)
	}
}
