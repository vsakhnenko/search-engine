package conf

import (
	"encoding/json"
	"io/ioutil"
	"os"

	"github.com/blevesearch/bleve/v2"
	"github.com/blevesearch/bleve/v2/mapping"
)

func SetupBleveIndex(indexPath, mappingPath string) (bleve.Index, error) {
	if _, err := os.Stat(indexPath); os.IsNotExist(err) {
		indexMapping, err := loadIndexMapping(mappingPath)
		if err != nil {
			return nil, err
		}
		return bleve.New(indexPath, indexMapping)
	}
	return bleve.Open(indexPath)
}

func loadIndexMapping(path string) (mapping.IndexMapping, error) {
	data, err := ioutil.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var idxMapping mapping.IndexMappingImpl
	if err := json.Unmarshal(data, &idxMapping); err != nil {
		return nil, err
	}
	return &idxMapping, nil
}
