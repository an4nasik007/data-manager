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

func AddBook(name, cat string) error {
	if !IsConnected() {
		return fmt.Errorf("нет подключения к базе данных")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 5*time.Second,
	)
	defer cancel()

	_, err := conn.Exec(ctx,
		"INSERT INTO books (name, cat) VALUES ($1, $2)",
		name, cat,
	)

	return err
}

func UpdateBook(id int, name, cat string) error {
	if !IsConnected() {
		return fmt.Errorf("нет подключения к базе данных")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 5*time.Second,
	)
	defer cancel()

	result, err := conn.Exec(ctx,
		"UPDATE books SET name = $1, cat = $2 WHERE id = $3",
		name, cat, id,
	)

	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("книга не найдена")
	}

	return nil
}

func DeleteBook(id int) error {
	if !IsConnected() {
		return fmt.Errorf("нет подключения к базе данных")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 5*time.Second,
	)
	defer cancel()

	result, err := conn.Exec(ctx,
		"DELETE FROM books WHERE id = $1",
		id,
	)

	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("книга не найдена")
	}

	return nil
}
