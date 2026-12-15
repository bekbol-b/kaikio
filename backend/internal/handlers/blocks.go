package handlers

// jsonOrNull is SQL NULL for a nil map (the request didn't send the field),
// so COALESCE keeps what is stored; pgx would send a nil map as JSON null.
func jsonOrNull[M ~map[string]V, V any](m M) any {
	if m == nil {
		return nil
	}
	return m
}
