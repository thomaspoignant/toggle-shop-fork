package db

import (
	"context"
	"math/rand"
	"sort"
	"sync"
	"time"
)

type SqliteDb struct {
	data map[string]map[int]*Product
	mu   sync.Mutex
}

func newSqliteDb() *SqliteDb {
	return &SqliteDb{data: buildDataMap()}
}

func (db *SqliteDb) Get(ctx context.Context, table string, id int) (*Product, error) {
	db.mu.Lock()
	defer db.mu.Unlock()

	time.Sleep(time.Duration(rand.Intn(16)+5) * time.Millisecond)

	t, err := tableData(db.data, table)
	if err != nil {
		return nil, err
	}
	p, ok := t[id]
	if !ok {
		return nil, nil
	}
	cp := *p
	return &cp, nil
}

func (db *SqliteDb) List(ctx context.Context, table string) ([]*Product, error) {
	db.mu.Lock()
	defer db.mu.Unlock()

	time.Sleep(time.Duration(rand.Intn(16)+5) * time.Millisecond)

	t, err := tableData(db.data, table)
	if err != nil {
		return nil, err
	}
	products := make([]*Product, 0, len(t))
	for _, p := range t {
		cp := *p
		products = append(products, &cp)
	}
	sort.Slice(products, func(i, j int) bool {
		return products[i].ID < products[j].ID
	})
	return products, nil
}
