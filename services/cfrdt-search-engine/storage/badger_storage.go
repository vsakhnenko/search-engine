package storage

import (
	"context"
	"encoding/json"
	"search-engine/models"

	"github.com/dgraph-io/badger/v4"
)

type BadgerDocumentStorage struct {
	db *badger.DB
}

func NewBadgerDocumentStorage(path string) (*BadgerDocumentStorage, error) {
	opts := badger.DefaultOptions(path)
	db, err := badger.Open(opts)
	if err != nil {
		return nil, err
	}
	return &BadgerDocumentStorage{db: db}, nil
}

func (b *BadgerDocumentStorage) Get(ctx context.Context, id string) (*models.Document, error) {
	var doc models.Document
	err := b.db.View(func(txn *badger.Txn) error {
		item, err := txn.Get([]byte(id))
		if err != nil {
			return err
		}
		return item.Value(func(val []byte) error {
			return json.Unmarshal(val, &doc)
		})
	})
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

func (b *BadgerDocumentStorage) Put(ctx context.Context, id string, doc *models.Document) error {
	val, err := json.Marshal(doc)
	if err != nil {
		return err
	}
	return b.db.Update(func(txn *badger.Txn) error {
		return txn.Set([]byte(id), val)
	})
}

func (b *BadgerDocumentStorage) Delete(ctx context.Context, id string) error {
	return b.db.Update(func(txn *badger.Txn) error {
		return txn.Delete([]byte(id))
	})
}

func (b *BadgerDocumentStorage) List(ctx context.Context) ([]*models.Document, error) {
	var docs []*models.Document
	err := b.db.View(func(txn *badger.Txn) error {
		it := txn.NewIterator(badger.DefaultIteratorOptions)
		defer it.Close()
		for it.Rewind(); it.Valid(); it.Next() {
			item := it.Item()
			err := item.Value(func(val []byte) error {
				var doc models.Document
				if err := json.Unmarshal(val, &doc); err != nil {
					return err
				}
				docs = append(docs, &doc)
				return nil
			})
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return docs, nil
}

func (b *BadgerDocumentStorage) Close() error {
	return b.db.Close()
}
