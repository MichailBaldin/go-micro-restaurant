package handlers

import "strconv"

func stringToUint64(s string) (uint64, error) {
	return strconv.ParseUint(s, 10, 64)
}

func toListResponse[T any](offset, limit int, list []T, key string) map[string]any {
	return map[string]any{
		"meta": meta{Offset: offset, Limit: limit, Count: len(list)},
		key:    list,
	}
}
