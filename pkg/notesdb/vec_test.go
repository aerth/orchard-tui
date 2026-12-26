package notesdb_test

import (
	"context"
	"database/sql"
	"log"
	"path/filepath"
	"testing"

	"github.com/aerth/mostly/mllm"
	"github.com/aerth/orchard-tui/pkg/notesdb"
	"github.com/aerth/orchard-tui/pkg/persistence"
	"gorm.io/gorm"
)

var client = mllm.Default()

var wip = true

func init() {
	if wip {
		return
	}
	notesdb.NewQueryFunc = func(ctx context.Context, name string, content string) ([]float32, error) {
		got, err := client.Embed(ctx, mllm.NewNomicQuery(content))
		if err != nil {
			return nil, err
		}
		return got.GetEmbeddings(), nil
	}
	notesdb.NewDocumentFunc = func(ctx context.Context, name string, content string) ([]float32, error) {
		got, err := client.Embed(ctx, mllm.NewNomicDocument(content))
		if err != nil {
			return nil, err
		}
		return got.GetEmbeddings(), nil
	}
}

func vquery(t *testing.T, name string, s string) notesdb.Document {
	ctx := t.Context()
	em, err := client.Embed(ctx, mllm.NewNomicQuery(s))
	if err != nil {
		t.Fatal(err)
	}
	return notesdb.Document{
		URI: name,
		V:   em.GetEmbeddings(),
	}
}

func vdoc(t *testing.T, name string, s string) notesdb.Document {
	ctx := t.Context()
	em, err := client.Embed(ctx, mllm.NewNomicDocument(s))
	if err != nil {
		t.Fatal(err)
	}
	return notesdb.Document{
		URI: name,
		V:   em.GetEmbeddings(),
	}
}

func TestVecMem(t *testing.T) {
	if wip || client.Host.Host == "" {
		t.SkipNow()
	}
	d1 := vdoc(t, "/tmp/hello.md", "hello world hi greetings")
	d2 := vdoc(t, "/tmp/goodbye.md", "bye see ya later goodbye g2g")
	q1 := vquery(t, "/q", "howdy")
	q2 := vquery(t, "/q", "g2g")
	{
		notes := notesdb.A{d1, d2}
		got := notes.Query(q1, 3)
		if len(got) != 2 {
			t.Fatalf("expected 2, got %d", len(got))
		}
		if got[0].URI != "/tmp/hello.md" {
			t.Fatalf("expected /tmp/hello.md, got %s", got[0].URI)
		}
	}
	{
		notes := notesdb.A{d1, d2}
		got := notes.Query(q2, 3)
		if len(got) != 2 {
			t.Fatalf("expected 2, got %d", len(got))
		}
		if got[0].URI != "/tmp/goodbye.md" {
			t.Fatalf("expected /tmp/goodbye.md, got %s", got[0].URI)
		}
	}
}

func TestVecDB(t *testing.T) {
	if wip || client.Host.Host == "" {
		t.SkipNow()
	}
	var err error
	ctx := t.Context()
	q1 := vquery(t, "/q", "howdy")
	q2 := vquery(t, "/q", "g2g")
	tempdb := filepath.Join(t.TempDir(), "test.db")
	println("tempdb", tempdb) // todo: make keep
	db := persistence.Opendb(tempdb)
	if db == nil {
		t.SkipNow()
		return
	}
	//err = db.Exec("CREATE EXTENSION vector;").Error
	if err != nil {
		t.Fatal(err)
	}
	err = db.AutoMigrate(&notesdb.Document{})
	if err != nil {
		t.Fatal(err)
	}

	// create rows in db
	{
		d1 := vdoc(t, "/tmp/hello.md", "hello world hi greetings")
		d2 := vdoc(t, "/tmp/goodbye.md", "bye see ya later goodbye g2g")
		notes := notesdb.A{d1, d2}
		for i := range notes {
			err := gorm.G[notesdb.Document](db).Create(ctx, &notes[i])
			if err != nil {
				t.Fatal(err)
			}
		}
	}

	d, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}

	defer func() {
		err := d.Close()
		if err != nil {
			t.Fatal(err)
		}
	}()

	println("sqlite-vec version", getVecVersion(d))
	for i := range 2 {
		q := q1.V
		if i == 1 {
			q = q2.V
		}
		func() {
			// get *sql.Rows
			//
			// Sqlite3 with vec extension
			// github.com/asg017/sqlite-vec-go-bindings
			got, err := d.QueryContext(ctx, `
			SELECT uri FROM documents WHERE embedding MATCH vec_f32(?)
	`, q)
			if err != nil {
				t.Fatalf("sql queryContext: %+v", err)
			}

			if got.Err() != nil {
				t.Fatal(got.Err())
			}
			defer func() {
				err := got.Close()
				if err != nil {
					t.Fatal(err)
				}
			}()

			j := 0
			for got.Next() {
				j++
				var uri string
				err := got.Scan(&uri)
				if err != nil {
					t.Fatal(err)
				}
				println("result", i, j, uri)
				if i == 0 && j == 1 && uri != "/tmp/hello.md" {
					t.Fatalf("expected /tmp/hello.md, got %s", uri)
				}
				if i == 1 && j == 1 && uri != "/tmp/goodbye.md" {
					t.Fatalf("expected /tmp/goodbye.md, got %s", uri)
				}
			}
		}()
	}
}

func getVecVersion(db *sql.DB) string {
	var vecVersion string
	err := db.QueryRow("select vec_version()").Scan(&vecVersion)
	if err != nil {
		log.Fatal(err)
	}
	return vecVersion
}
