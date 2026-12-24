package cache

import "fmt"

const CursorVersionKey = "products:cursor:version"

func CursorKey(version string, afterID uint, limit int) string {
	return fmt.Sprintf(
		"products:cursor:v%s:after:%d:limit:%d",
		version,
		afterID,
		limit,
	)
}

func OffsetKey(version string, page, limit int) string {
	return fmt.Sprintf(
		"products:offset:v%s:page:%d:limit:%d",
		version,
		page,
		limit,
	)
}
