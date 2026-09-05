package handlers

type FieldErrors map[string][]string

func (f FieldErrors) HasErrors() bool {
	return len(f) > 0
}
