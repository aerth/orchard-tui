//go:build !cgo

package persistence

import "gorm.io/gorm"

func Opendb(dbfile string) *gorm.DB {
}

func Closedb() {}
