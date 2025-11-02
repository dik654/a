package repository

import (
	"fmt"
	"strings"
)

func BuildTableName(network, currency, suffix string) string {
	return fmt.Sprintf("%s_%s_%s", strings.ToLower(network), strings.ToLower(currency), suffix)
}
