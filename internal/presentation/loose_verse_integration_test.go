package presentation

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/steven230500/introduce-api/internal/db"
)

// A passage projected without being added to the service has to survive a
// round trip, or a phone or a stage screen that connects while it is up would
// show the service underneath instead of what the congregation is reading.
func TestALoosePassageSurvivesBeingStored(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}

	var userID uuid.UUID
	if err := pool.QueryRow(ctx,
		`insert into users (email, password_hash) values ($1, 'x') returning id`,
		uuid.NewString()+"@test.invalid").Scan(&userID); err != nil {
		t.Fatal(err)
	}

	repo := NewRepo(pool)
	loose := json.RawMessage(`{"content":"\"Porque de tal manera amó Dios al mundo\"","reference":"Juan 3:16 • RVR1960"}`)
	if _, err := repo.Upsert(ctx, userID, State{IsLive: true, LooseVerse: loose}); err != nil {
		t.Fatal(err)
	}

	got, err := repo.Get(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(got.LooseVerse, &decoded); err != nil {
		t.Fatalf("stored passage did not come back: %v", err)
	}
	if decoded["reference"] != "Juan 3:16 • RVR1960" {
		t.Fatalf("got %v", decoded)
	}

	// Taking it down has to reach the other windows too: an absent passage is
	// stored as nothing, not as the last one that was up.
	if _, err := repo.Upsert(ctx, userID, State{IsLive: true}); err != nil {
		t.Fatal(err)
	}
	got, err = repo.Get(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.LooseVerse) != 0 {
		t.Fatalf("the passage stayed up: %s", got.LooseVerse)
	}
}
