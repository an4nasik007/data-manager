package database

import (
	"context"
	"fmt"
	"time"
)

type Book struct {
	ID   int
	Name string
	Cat  string
}

func GetBooks() ([]Book, error) {
	if !IsConnected() {
		return nil, fmt.Errorf("нет подключения к базе данных")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 5*time.Second,
	)
	defer cancel()

	rows, err := conn.Query(ctx,
		"SELECT id, name, cat FROM books ORDER BY id",
	)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	books := make([]Book, 0)

	for rows.Next() {
		var book Book

		err := rows.Scan(
			&book.ID,
			&book.Name,
			&book.Cat,
		)

		if err != nil {
			return nil, err
		}

		books = append(books, book)
	}

	return books, rows.Err()
}
