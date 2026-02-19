package ddd

// WriteRepository handles write operations for Entity.
// Users implement their own methods based on their needs.
type WriteRepository[T Entity] interface{}

// ReadRepository handles read operations for Entity.
// Users implement their own methods based on their needs.
type ReadRepository[T Entity] interface{}
