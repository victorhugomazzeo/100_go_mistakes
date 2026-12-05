package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"sync"
	"sync/atomic"
	"time"
)

// openFakeServer returns a pool connected to a fake database server that, like
// max_connections in PostgreSQL, accepts at most 20 connections at the same
// time. Connection 21 fails with "too many connections".
func openFakeServer() *sql.DB {
	return sql.OpenDB(&fakeServer{})
}

// simulateTraffic sends 50 requests at the same time. Each one takes a
// connection from the pool, holds it for 50ms as if running a slow query, and
// gives it back. It returns how many requests failed and the last error.
func simulateTraffic(db *sql.DB) (failed int, err error) {
	var mu sync.Mutex
	var wg sync.WaitGroup

	for range 50 {
		wg.Go(func() {
			conn, connErr := db.Conn(context.Background())
			if connErr != nil {
				mu.Lock()
				failed++
				err = connErr
				mu.Unlock()
				return
			}

			time.Sleep(50 * time.Millisecond)
			conn.Close()
		})
	}

	wg.Wait()
	return failed, err
}

// fakeServer counts the open connections and refuses new ones above 20.
type fakeServer struct {
	open atomic.Int32
}

func (s *fakeServer) Connect(context.Context) (driver.Conn, error) {
	if s.open.Add(1) > 20 {
		s.open.Add(-1)
		return nil, errors.New("too many connections")
	}
	return fakeConn{&s.open}, nil
}

func (s *fakeServer) Driver() driver.Driver { return s }

func (s *fakeServer) Open(string) (driver.Conn, error) {
	return s.Connect(context.Background())
}

// fakeConn only knows how to close: it is never used to run SQL.
type fakeConn struct {
	open *atomic.Int32
}

func (c fakeConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not supported") }
func (c fakeConn) Begin() (driver.Tx, error)           { return nil, errors.New("not supported") }
func (c fakeConn) Close() error                        { c.open.Add(-1); return nil }
