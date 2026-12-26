//go:build cgo

package persistence

import (
	"log"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/aerth/mostly/mllm"
	// vec "github.com/asg017/sqlite-vec-go-bindings/cgo"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// TODO: deduplicate tilde
func tilde(s string) string {
	if s == "" {
		return s
	}
	s = strings.Replace(s, "~/", os.ExpandEnv("$HOME")+"/", 1)
	return os.ExpandEnv(s)
}

func Opendb(dbfile string) *gorm.DB {
	if dbfile == "" {
		return nil
	}
	dbfile = tilde(dbfile)
	//vec.Auto()
	db, err := gorm.Open(sqlite.Open(dbfile), &gorm.Config{})
	if err != nil {
		slog.Error("opening db failed, will proceed with no persistence", "err", err)
		time.Sleep(time.Second * 2)
		return nil
	}
	if err := db.AutoMigrate(&mllm.ChatMessage{}); err != nil {
		slog.Error("db migrations failed", "err", err)
		Closedb(db)
		log.Fatalln("update to latest version and try again")
	}
	return db
}

func Closedb(db *gorm.DB) {
	if db == nil {
		return
	}
	sqldb, _ := db.DB()
	if sqldb != nil {
		if err := sqldb.Close(); err != nil {
			slog.Error("closing db", "err", err)
		} else {
			slog.Info("closed db")
			println("closed db")
		}
	}
}
