package db

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"github.com/antonybholmes/go-dna"
	"github.com/antonybholmes/go-sys/log"
)

type (
	DnaDB struct {
		CacheMap map[string]*dna.AssemblyDB
		Dir      string
	}
)

var (
	instance *DnaDB
	once     sync.Once
)

func Init(dir string) {
	once.Do(func() {
		instance = NewDnaDB(dir)
	})

}

func NewDnaDB(dir string) *DnaDB {
	cacheMap := make(map[string]*dna.AssemblyDB)

	files, err := os.ReadDir(dir)

	log.Debug().Msgf("---- dna ----")

	if err != nil {
		log.Fatal().Msgf("dna error opening %s", dir)
	}

	for _, file := range files {
		fileInfo, err := os.Stat(filepath.Join(dir, file.Name()))
		if err != nil {
			log.Debug().Msgf("%s", err)
			continue
		}

		if fileInfo.IsDir() {
			db := dna.NewAssemblyDB(filepath.Join(dir, file.Name()))
			cacheMap[file.Name()] = db
		}
	}

	return &DnaDB{Dir: dir, CacheMap: cacheMap}
}

func List() []string {

	ids := make([]string, 0, len(instance.CacheMap))

	for id := range instance.CacheMap {
		ids = append(ids, id)
	}

	sort.Strings(ids)

	return ids
}

func DB(assembly string) (*dna.AssemblyDB, error) {

	//log.Debug().Msgf("key %s", key)

	_, ok := instance.CacheMap[assembly]

	if !ok {

		dir := filepath.Join(instance.Dir, assembly)

		_, err := os.Stat(dir)

		if err != nil {
			return nil, fmt.Errorf("%s is not a valid assembly", assembly)
		}

		db := dna.NewAssemblyDB(dir)

		instance.CacheMap[assembly] = db
	}

	return instance.CacheMap[assembly], nil
}
