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

// A moment in the service lives in the same ordered list as the songs and the
// sermon, so the column has to accept it like any other item.
func TestAServiceCanBeDividedIntoMoments(t *testing.T) {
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

	if err := repo.AddItems(ctx, orgID, collectionID, []ItemInput{
		{ItemType: "section", ContentJSON: json.RawMessage(`{"title":"Alabanza"}`)},
		{ItemType: "free_slide", ContentJSON: json.RawMessage(`{"text":"Bienvenidos"}`)},
		{ItemType: "section", ContentJSON: json.RawMessage(`{"title":"Prédica"}`)},
	}); err != nil {
		t.Fatal(err)
	}

	services, err := repo.List(ctx, orgID)
	if err != nil {
		t.Fatal(err)
	}
	items := services[0].Items
	if len(items) != 3 {
		t.Fatalf("items = %d, want 3", len(items))
	}
	if items[0].ItemType != "section" || items[2].ItemType != "section" {
		t.Fatalf("types = %s, %s, %s", items[0].ItemType, items[1].ItemType, items[2].ItemType)
	}

	// A type nobody defined is still refused: the check constraint is there to
	// keep the set list to shapes the app can draw.
	if err := repo.AddItems(ctx, orgID, collectionID, []ItemInput{{ItemType: "carpeta"}}); err == nil {
		t.Fatal("an unknown item type was accepted")
	}
}
