package entity

type ListParams struct {
}

type ListResult[T any] struct {
	Items []T
}
