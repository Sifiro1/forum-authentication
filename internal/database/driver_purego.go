//go:build !cgo

package database

import (
	_ "modernc.org/sqlite"
)

func init() {
	driverName = "sqlite"
}
