// Package util provides helpers shared by the backend services.
// REVIEW: У Ptr пока нет потребителей. Оценить, нужен ли ему отдельный пакет.
package util

// Ptr returns a pointer to a copy of i.
func Ptr[T any](i T) *T {
	return &i
}
