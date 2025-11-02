package handler

import (
	"database/sql"
	"strconv"
	"time"

	"github.com/shopspring/decimal"
)

func nullTimeToStr(t sql.NullTime) string {
	if t.Valid {
		return strconv.FormatInt(t.Time.Unix(), 10)
	}
	return ""
}

func nullFloatToStr(f sql.NullFloat64) string {
	if f.Valid {
		return strconv.FormatFloat(f.Float64, 'f', -1, 64)
	}
	return ""
}

func nullStringToStr(s sql.NullString) string {
	if s.Valid {
		return s.String
	}
	return ""
}

func timeToStr(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return strconv.FormatInt(t.Unix(), 10)
}

func decimalToStr(d decimal.Decimal) string {
	if d.IsZero() {
		return "0"
	}
	return d.String()
}
