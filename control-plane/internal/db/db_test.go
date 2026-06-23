package db

import (
	"context"
	"os"
	"testing"
)

func testURL(t *testing.T) string {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping DB integration test")
	}
	return url
}

func TestMigrateAndConnect(t *testing.T) {
	url := testURL(t)
	if err := Migrate(url); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	pool, err := Connect(context.Background(), url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer pool.Close()
	// messages 테이블이 존재해야 한다.
	var n int
	err = pool.QueryRow(context.Background(),
		"SELECT count(*) FROM messages").Scan(&n)
	if err != nil {
		t.Fatalf("query messages: %v", err)
	}
	err = pool.QueryRow(context.Background(),
		"SELECT count(*) FROM message_reactions").Scan(&n)
	if err != nil {
		t.Fatalf("query message_reactions: %v", err)
	}
}
