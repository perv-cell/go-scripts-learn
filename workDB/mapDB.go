package main

import (
	"context"
	"database/sql"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

func main() {

}

type SQLMap struct {
	db        *sql.DB
	creatStmt *sql.Stmt
	getStmt   *sql.Stmt
	setStmt   *sql.Stmt
	delStmt   *sql.Stmt
	timeout   time.Duration
}

// SQLMap представляет карту, которая хранится в SQL-базе данных
func NewSQLMap(db *sql.DB) (*SQLMap, error) {
	timeout := 60 * time.Millisecond
	m := &SQLMap{db: db, timeout: timeout}
	err := m.prepare()
	if err != nil {
		m.Close()
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	_, err = m.creatStmt.ExecContext(ctx)
	if err != nil {
		return nil, err
	}
	return m, nil
}

func (m *SQLMap) prepare() error {
	var err error
	const (
		sqlSch = "create table if not exists map(key string primary key, val blob)"
		sqlGet = "select val from map where key = ?"
		sqlSet = `
            insert into map(key, val) values (?, ?)
            on conflict (key) do update set val = excluded.val`
		sqlDel = "delete from map where key = ?"
	)

	m.creatStmt, err = m.db.Prepare(sqlSch)
	if err != nil {
		return err
	}
	m.getStmt, err = m.db.Prepare(sqlGet)
	if err != nil {
		return err
	}
	m.setStmt, err = m.db.Prepare(sqlSet)
	if err != nil {
		return err
	}
	m.delStmt, err = m.db.Prepare(sqlDel)
	if err != nil {
		return err
	}
	return nil
}

// SetTimeout устанавливает максимальное время выполнения
// отдельного метода карты.
func (s *SQLMap) SetTimeout(d time.Duration) {
	s.timeout = d
}

// Get возвращает значение для указанного ключа.
// Если такого ключа нет - возвращает ошибку sql.ErrNoRows.
func (s *SQLMap) Get(key string) (any, error) {
	var val any
	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()
	row := s.getStmt.QueryRowContext(ctx, key)
	err := row.Scan(&val)
	if err != nil {
		return nil, err
	}
	return val, nil
}

// Set устанавливает значение для указанного ключа.
// Если такой ключ уже есть - затирает старое значение (это не считается ошибкой).
func (s *SQLMap) Set(key string, val any) error {
	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()
	_, err := s.setStmt.ExecContext(ctx, key, val)
	if err != nil {
		return err
	}
	return nil
}

// SetItems устанавливает значения указанных ключей.
func (s *SQLMap) SetItems(items map[string]any) error {
	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	tx.StmtContext(ctx, s.setStmt)

	for key, val := range items {
		_, err = tx.ExecContext(ctx, key, val)
		if err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

// Delete удаляет запись карты с указанным ключом.
// Если такого ключа нет - ничего не делает (это не считается ошибкой).
func (s *SQLMap) Delete(key string) error {
	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()
	_, err := s.delStmt.ExecContext(ctx, key)
	if err != nil {
		return err
	}
	return nil
}

// Close освобождает ресурсы, занятые картой в базе.
func (m *SQLMap) Close() error {
	var anyErr error
	for _, stmt := range []*sql.Stmt{m.getStmt, m.setStmt, m.delStmt} {
		if stmt == nil {
			continue
		}
		if err := stmt.Close(); anyErr == nil {
			anyErr = err
		}
	}
	return anyErr
}
