// Package notesdb for notes
package notesdb

import (
	"context"
	"slices"
	"sort"

	"github.com/aerth/mostly/vector256"
)

var (
	NewDocumentFunc func(ctx context.Context, name string, content string) ([]float32, error)
	NewQueryFunc    func(ctx context.Context, name string, content string) ([]float32, error)
)

// Document references a document, does not contain the actual contents
type Document struct {
	ID    uint                `gorm:"primarykey"`
	URI   string              `gorm:"null"`                                       // unused here, but used to reference actual content
	V     vector256.Vector256 `json:"-" gorm:"column:embedding;type:vector(256)"` // is []float32
	Score float32             `gorm:"-"`
}

type (
	A         = Documents
	Documents []Document
	D         = Document
)

// Query (in-memory) known documents against a query
func (docs Documents) Query(q Document, n int) A {
	if q.V == nil || len(q.V) != vector256.VarLen {
		panic("check query vector")
	}
	if len(docs) == 0 {
		return nil
	}
	n = min(n, len(docs))
	a := slices.Clone(docs)
	for i := range a {
		a[i].Score = dotProduct(q.V, a[i].V)
	}
	sort.Slice(a, func(i, j int) bool {
		return a[i].Score > a[j].Score // descending
	})
	return a[:n]
}

func dotProduct[T float32 | float64](v1, v2 []T) T {
	if len(v1) != len(v2) {
		panic("vectors must be same length")
	}
	var dot T
	for i := range v1 {
		dot += v1[i] * v2[i]
	}
	return dot
}
