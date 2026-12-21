package dbx

import (
	"database/sql"
	"fmt"
	"log/slog"

	//    import sqlite
	_ "github.com/mattn/go-sqlite3"
)

var conn *sql.DB

func init() {
	var err error

	conn, err = sql.Open("sqlite3", "./app.db")

	if err != nil {

		panic(err)
	}
}

func Connection() *sql.DB {
	return conn
}

type Object struct {
	Filename     string
	ObjectSize   int
	StartAddress int64
	Object_key   string
	Parts        int
}

func InsertObject(filename string, objectSize int, startAddress int64, object_key string, parts int) error {

	createTableQuery := `
        CREATE TABLE IF NOT EXISTS object_mapping (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            file_name TEXT NOT NULL,
            object_size INTEGER NOT NULL,
            start_address INTEGER NOT NULL,
            object_key TEXT NOT NULL,
            parts INTEGER NOT NULL
        );
    `

	_, err := conn.Exec(createTableQuery)
	if err != nil {
		return fmt.Errorf("failed to create object_mapping table: %w", err)
	}

	query := `INSERT INTO object_mapping (file_name,object_size,start_address,object_key,parts)
	        VALUES (?, ?, ?, ?, ?)`

	result, err := conn.Exec(query, filename, objectSize, startAddress, object_key, parts)

	if err != nil {

		return err
	}
	_, err = result.RowsAffected()

	if err != nil {

		return err
	}

	return nil
}

func Select(object_key string) (*Object, error) {

	var object Object

	query := `SELECT file_name, object_size, start_address, object_key, parts FROM object_mapping WHERE object_key = ?`

	err := conn.QueryRow(query, object_key).Scan(
		&object.Filename,
		&object.ObjectSize,
		&object.StartAddress,
		&object.Object_key,
		&object.Parts,
	)

	if err != nil {
		return nil, err
	}

	return &object, nil
}

type Cursor struct {
	ID int64
}

type Replication struct {
	ID            int64
	ObjectID      string
	SourceIP      string
	DestinationIP string
	Status        string
}

type ReplicationStatus string

const (
	StatusPending  ReplicationStatus = "pending"
	StatusComplete ReplicationStatus = "completed"
)

func InsertReplication(objectID, sourceIP, destinationIp string, status ReplicationStatus) error {

	query := `

	CREATE TABLE IF NOT EXISTS replication_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    object_id INTEGER NOT NULL,
    source_ip TEXT NOT NULL,
    destination_ip TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'completed')),

    FOREIGN KEY (object_id) REFERENCES object_table(id)
);
`

	queryInsert := `
		INSERT INTO replication_logs (object_id, source_ip, destination_ip, status) VALUES (?, ?, ?, ?)
`

	_, err := conn.Exec(query)

	if err != nil {
		return fmt.Errorf("failed: insert replication log! %v", err)
	}

	_, err = conn.Exec(queryInsert, objectID, sourceIP, destinationIp, status)

	if err != nil {
		return fmt.Errorf("failed: insert replication log! %v", err)
	}

	return nil
}

func CompleteStatusReplication(ID int64) error {

	queryUpdate := `UPDATE replication_logs SET status = ? WHERE id = ?`

	_, err := conn.Exec(queryUpdate, StatusComplete, ID)

	if err != nil {
		return fmt.Errorf("failed to update the replication log status to more: %v", err)
	}

	return nil
}

func ReadReplicationLog(after *Cursor) ([]Replication, error) {

	query := `SELECT id, object_id, source_ip, destination_ip, status WHERE status = ?`
	var args []any
	var replications []Replication

	args = append(args, StatusPending)
	if after != nil {
		query += "AND id > ?"
		args = append(args, after.ID)
	}

	rows, err := conn.Query(query, args)

	if err != nil {
		return []Replication{}, fmt.Errorf(" %v", err)
	}

	defer func() {
		closeErr := rows.Close()

		if err != nil {

			if closeErr != nil {
				slog.Error("Failed to close rows:", "err", err)
			}
			return
		}

		err = closeErr

	}()

	for rows.Next() {

		var item Replication

		if err := rows.Scan(&item.ID, &item.ObjectID, &item.SourceIP, &item.DestinationIP, &item.Status); err != nil {
			return []Replication{}, fmt.Errorf("%v", err)
		}
		replications = append(replications, item)
	}
	return replications, rows.Err()
}
