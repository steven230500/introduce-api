package collections

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/steven230500/introduce-api/internal/db"
)

// A sermon is written once with the pastor and corrected several times after,
// so what is stored has to take a new set of points without losing the title,
// the design or anything else the item carries.
func TestAnItemsContentCanBeCorrectedWithoutLosingTheRest(t *testing.T) {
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

	var orgID, collectionID uuid.UUID
	if err := pool.QueryRow(ctx, `insert into organizations (name) values ('Iglesia') returning id`).Scan(&orgID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `insert into collections (org_id, name) values ($1, 'Domingo') returning id`,
		orgID).Scan(&collectionID); err != nil {
		t.Fatal(err)
	}
	repo := NewRepo(pool)

	if err := repo.AddItems(ctx, orgID, collectionID, []ItemInput{{
		ItemType:    "sermon",
		ContentJSON: json.RawMessage(`{"title":"El llamado","points":["Mateo 9:9"],"notes_for_stage":"leer despacio"}`),
	}}); err != nil {
		t.Fatal(err)
	}

	content := func() map[string]any {
		services, err := repo.List(ctx, orgID)
		if err != nil {
			t.Fatal(err)
		}
		var out map[string]any
		if err := json.Unmarshal(services[0].Items[0].ContentJSON, &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	itemID := func() uuid.UUID {
		services, err := repo.List(ctx, orgID)
		if err != nil {
			t.Fatal(err)
		}
		return services[0].Items[0].ID
	}()

	err = repo.UpdateItem(ctx, orgID, itemID, map[string]any{
		"content": map[string]any{"points": []any{"Mateo 9:9", "Lucas 5:27"}},
	})
	if err != nil {
		t.Fatal(err)
	}

	got := content()
	if points, _ := got["points"].([]any); len(points) != 2 {
		t.Fatalf("points = %v, want two", got["points"])
	}
	if got["title"] != "El llamado" {
		t.Fatalf("the title was lost: %v", got["title"])
	}
	if got["notes_for_stage"] != "leer despacio" {
		t.Fatalf("a key nobody sent was lost: %v", got["notes_for_stage"])
	}

	// A title and new content in the same request: Postgres refuses two
	// assignments to one column, so they have to arrive as a single merge.
	err = repo.UpdateItem(ctx, orgID, itemID, map[string]any{
		"title":   "El llamado de Mateo",
		"content": map[string]any{"points": []any{"Mateo 9:9"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	got = content()
	if got["title"] != "El llamado de Mateo" {
		t.Fatalf("title = %v", got["title"])
	}
	if points, _ := got["points"].([]any); len(points) != 1 {
		t.Fatalf("points = %v, want one", got["points"])
	}

	if err := repo.UpdateItem(ctx, orgID, itemID, map[string]any{"content": "no soy un objeto"}); err == nil {
		t.Fatal("content that is not an object was accepted")
	}
}
