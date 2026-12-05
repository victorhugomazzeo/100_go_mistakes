// Mistake #78: Common SQL mistakes
//
//  1. sql.Open does not connect to the database. Call Ping to check it.
//  2. The connection pool has no limits by default. Configure it.
//  3. Building a query by concatenating strings allows SQL injection. Use a
//     prepared statement with placeholders.
//  4. Scanning a NULL column into a string fails. Use sql.NullString.
//  5. rows.Next also returns false on errors. Check rows.Err after the loop.
package main

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite" // registers the "sqlite" driver in its init
)

func main() {
	db := newDB()
	defer db.Close()

	mistake1() // sql.Open does not connect
	fix1()

	mistake2() // connection pool has no limits
	fix2()

	mistake3(db) // SQL injection
	fix3(db)

	mistake4(db) // scanning NULL into a string
	fix4(db)

	mistake5(db) // rows.Next returns false on errors
	fix5(db)
}

// newDB opens an in-memory SQLite database with an emp table. The employee
// with id 1 is in sales; the one with id 2 has a NULL department.
func newDB() *sql.DB {
	db, err := sql.Open("sqlite", "file::memory:?cache=shared")
	if err != nil {
		panic(err)
	}

	_, err = db.Exec(`
		CREATE TABLE emp (id INTEGER, dep TEXT, age INTEGER);
		INSERT INTO emp VALUES (1, 'sales', 30), (2, NULL, 25);`)
	if err != nil {
		panic(err)
	}

	return db
}

func mistake1() {
	// sql.Open only checks its arguments and creates the pool. It does not
	// connect, so a path that does not exist still returns no error.
	db, err := sql.Open("sqlite", "file:missing-dir/app.db")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	// Prints <nil>: it looks fine, but the first query will fail later.
	fmt.Printf("mistake1: open err %v\n", err)
}

func fix1() {
	db, err := sql.Open("sqlite", "file:missing-dir/app.db")
	if err != nil {
		panic(err)
	}
	defer db.Close()
	err = db.Ping() // fix: check the connection
	fmt.Printf("fix1: open err %v\n", err)
}

func mistake2() {
	// The pool keeps the default settings: no limit on open connections and
	// only 2 idle connections kept after use.
	db := openFakeServer()
	defer db.Close()

	// The pool tries to open 50 connections at once. The server accepts 20
	// and refuses 30. After the peak, the pool keeps 2 and closes 18.
	failed, err := simulateTraffic(db)
	fmt.Printf("mistake2: %d of 50 failed (%v), closed after peak: %d\n", failed, err, db.Stats().MaxIdleClosed)
}

func fix2() {
	db := openFakeServer()
	defer db.Close()
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(10)

	failed, err := simulateTraffic(db)

	fmt.Printf("fix2: %d of 50 failed (%v), closed after peak: %d\n", failed, err, db.Stats().MaxIdleClosed)
}

func mistake3(db *sql.DB) {
	// The id comes from the user, who sends SQL instead of a number.
	id := "1 OR 1=1"

	// Sprintf pastes the id into the query text, so it becomes part of the
	// SQL: WHERE id = 1 OR 1=1. 1=1 is always true, so every row matches.
	query := fmt.Sprintf("SELECT age FROM emp WHERE id = %s", id)
	rows, err := db.Query(query)
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	n := 0
	for rows.Next() {
		n++
	}

	// Prints 2 rows: the whole table leaked, instead of at most one employee.
	fmt.Printf("mistake3: %d rows\n", n)
}

func fix3(db *sql.DB) {
	id := "1 OR 1=1"
	stmt, err := db.Prepare("SELECT age FROM emp WHERE id=?")
	if err != nil {
		panic(err)
	}
	defer stmt.Close()

	rows, err := stmt.Query(id)
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	n := 0
	for rows.Next() {
		n++
	}

	fmt.Printf("fix3: %d rows\n", n)
}

func mistake4(db *sql.DB) {
	// A string always holds a value, even if it is "". It cannot hold NULL,
	// which means no value at all.
	var dep string

	// Employee 2 has a NULL department, so Scan has nowhere to put it and
	// returns an error instead of pretending NULL is "".
	err := db.QueryRow("SELECT dep FROM emp WHERE Id=2").Scan(&dep)
	fmt.Printf("mistake4: dep %q, err %v\n", dep, err)
}

func fix4(db *sql.DB) {
	var dep sql.NullString
	err := db.QueryRow("SELECT dep FROM emp WHERE Id=2").Scan(&dep)
	fmt.Printf("fix4: dep %q, valid %v, err %v\n", dep.String, dep.Valid, err)
}

func mistake5(db *sql.DB) {
	// The first row works (the age of employee 1). The second one fails: the
	// absolute value of the smallest int64 does not fit in an int64. It plays
	// the role of a connection lost in the middle of the reading.
	rows, err := db.Query("SELECT age FROM emp WHERE id = 1 UNION ALL SELECT abs(-9223372036854775808)")
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	// rows.Next returns false both when the rows are over and when fetching
	// the next row fails. The loop cannot tell the two apart.
	n := 0
	for rows.Next() {
		n++
	}

	// err is still the one from db.Query, so it prints <nil>: one row is
	// missing and nobody notices.
	fmt.Printf("mistake5: read %d rows, err %v\n", n, err)
}

func fix5(db *sql.DB) {
	rows, err := db.Query("SELECT age FROM emp WHERE id = 1 UNION ALL SELECT abs(-9223372036854775808)")
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	n := 0
	for rows.Next() {
		n++
	}

	err = rows.Err() // fix: check for errors after the loop

	fmt.Printf("fix5: read %d rows, err %v\n", n, err)
}
