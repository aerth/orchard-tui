package search

import (
	"errors"
	"slices"
)

type HasEmbedding interface {
	GetEmbedding() *[]float32
}

type match[T HasEmbedding] struct {
	item  T
	score float32
}

func DotProduct(v1, v2 []float32) (float32, error) {
	if len(v1) != len(v2) {
		return 0, errors.New("vectors must have the same length")
	}
	var dot float32
	for i := range v1 {
		dot += v1[i] * v2[i]
	}
	return dot, nil
}

func FindTopN[T HasEmbedding](target []float32, pool []T, n int) ([]T, []float32, error) {
	if len(pool) == 0 {
		return nil, nil, errors.New("empty pool")
	}
	if n <= 0 {
		return nil, nil, errors.New("n must be greater than 0")
	}

	if n > len(pool) {
		n = len(pool)
	}

	matches := make([]match[T], len(pool))

	for i, item := range pool {
		vec := item.GetEmbedding()
		if vec == nil {
			return nil, nil, errors.New("found nil embedding pointer")
		}

		score, err := DotProduct(target, *vec)
		if err != nil {
			return nil, nil, err
		}

		matches[i] = match[T]{item: item, score: score}
	}

	slices.SortFunc(matches, func(a, b match[T]) int {
		if a.score > b.score {
			return -1
		}
		if a.score < b.score {
			return 1
		}
		return 0
	})

	resultItems := make([]T, n)
	resultScores := make([]float32, n)
	for i := 0; i < n; i++ {
		resultItems[i] = matches[i].item
		resultScores[i] = matches[i].score
	}

	return resultItems, resultScores, nil
}

type indexMatch struct {
	index int
	score float32
}

func FindTopI(target []float32, pool [][]float32, n int) ([]int, []float32, error) {
	if len(pool) == 0 {
		return nil, nil, errors.New("empty pool")
	}
	if n <= 0 {
		return nil, nil, errors.New("n must be greater than 0")
	}

	if n > len(pool) {
		n = len(pool)
	}

	matches := make([]indexMatch, len(pool))

	for i, vec := range pool {
		if vec == nil {
			return nil, nil, errors.New("found nil vector in pool")
		}

		score, err := DotProduct(target, vec)
		if err != nil {
			return nil, nil, err
		}

		matches[i] = indexMatch{index: i, score: score}
	}

	slices.SortFunc(matches, func(a, b indexMatch) int {
		if a.score > b.score {
			return -1
		}
		if a.score < b.score {
			return 1
		}
		return 0
	})

	resultIndices := make([]int, n)
	resultScores := make([]float32, n)
	for i := 0; i < n; i++ {
		resultIndices[i] = matches[i].index
		resultScores[i] = matches[i].score
	}

	return resultIndices, resultScores, nil
}
