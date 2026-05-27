package cdc

import (
	"fmt"
	"time"

	"github.com/go-mysql-org/go-mysql/schema"
)

func colIndex(table *schema.Table, name string) int {
	for i, c := range table.Columns {
		if c.Name == name {
			return i
		}
	}
	return -1
}

func cellString(row []interface{}, idx int) string {
	if idx < 0 || idx >= len(row) || row[idx] == nil {
		return ""
	}
	switch v := row[idx].(type) {
	case string:
		return v
	case []byte:
		return string(v)
	default:
		return fmt.Sprint(v)
	}
}

func cellInt64(row []interface{}, idx int) int64 {
	if idx < 0 || idx >= len(row) || row[idx] == nil {
		return 0
	}
	switch v := row[idx].(type) {
	case int64:
		return v
	case int32:
		return int64(v)
	case int:
		return int64(v)
	case uint64:
		return int64(v)
	case float64:
		return int64(v)
	case []byte:
		var n int64
		_, _ = fmt.Sscan(string(v), &n)
		return n
	default:
		var n int64
		_, _ = fmt.Sscan(fmt.Sprint(v), &n)
		return n
	}
}

func cellInt(row []interface{}, idx int) int {
	return int(cellInt64(row, idx))
}

func cellTime(row []interface{}, idx int) time.Time {
	if idx < 0 || idx >= len(row) || row[idx] == nil {
		return time.Now().UTC()
	}
	switch v := row[idx].(type) {
	case time.Time:
		return v.UTC()
	case []byte:
		if t, err := time.Parse("2006-01-02 15:04:05", string(v)); err == nil {
			return t.UTC()
		}
	default:
		if t, err := time.Parse("2006-01-02 15:04:05", fmt.Sprint(v)); err == nil {
			return t.UTC()
		}
	}
	return time.Now().UTC()
}
