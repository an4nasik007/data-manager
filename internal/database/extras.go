package database

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

type GenreStat struct {
	Genre string
	Count int
}

// Сохранение обложки книги
func SaveCover(id int, data []byte) error {
	if !IsConnected() {
		return fmt.Errorf("нет подключения к БД")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 5*time.Second,
	)
	defer cancel()

	_, err := conn.Exec(ctx, `
		INSERT INTO book_covers (book_id, image_data)
		VALUES ($1, $2)
		ON CONFLICT (book_id)
		DO UPDATE SET image_data = EXCLUDED.image_data
	`, id, data)

	return err
}

// Получение обложки
func GetCover(id int) ([]byte, error) {
	if !IsConnected() {
		return nil, fmt.Errorf("нет подключения к БД")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 5*time.Second,
	)
	defer cancel()

	var data []byte

	err := conn.QueryRow(ctx, `
		SELECT image_data
		FROM book_covers
		WHERE book_id = $1
	`, id).Scan(&data)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	return data, err
}

// Удаление обложки
func DeleteCover(id int) error {
	if !IsConnected() {
		return fmt.Errorf("нет подключения к БД")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 5*time.Second,
	)
	defer cancel()

	_, err := conn.Exec(ctx,
		"DELETE FROM book_covers WHERE book_id = $1",
		id,
	)

	return err
}

// Статистика по жанрам
func GetGenreStats() ([]GenreStat, error) {
	if !IsConnected() {
		return nil, fmt.Errorf("нет подключения к БД")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 5*time.Second,
	)
	defer cancel()

	rows, err := conn.Query(ctx, `
		SELECT cat, COUNT(*)
		FROM books
		GROUP BY cat
		ORDER BY COUNT(*) DESC, cat
	`)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var stats []GenreStat

	for rows.Next() {
		var stat GenreStat

		if err := rows.Scan(
			&stat.Genre, &stat.Count,
		); err != nil {
			return nil, err
		}

		stats = append(stats, stat)
	}

	return stats, rows.Err()
}
