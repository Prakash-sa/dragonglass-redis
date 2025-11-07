package persist

import (
	"encoding/gob"
	"os"
	"path/filepath"
	"time"

	"github.com/example/dragonglass-redis/internal/store"
)

func SaveSnapshot(dir string, db *store.DB) error {
	f, err := os.Create(filepath.Join(dir, time.Now().Format("20060102-150405")+".snap"))
	if err != nil {
		return err
	}
	defer f.Close()
	enc := gob.NewEncoder(f)
	tmp := make(map[string][]byte)
	now := time.Now().UnixNano()
	db.Range(func(k string, val []byte, exp int64) {
		if exp == 0 || now < exp {
			tmp[k] = append([]byte(nil), val...)
		}
	})
	return enc.Encode(tmp)
}

func LoadSnapshot(_ string, _ *store.DB) error {
	// left as an exercise; AOF recovery is primary
	return nil
}
