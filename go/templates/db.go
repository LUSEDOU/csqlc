package db

import (
	"database/sql"
	"fmt"
)

type GetUserParams struct {
	ID int
}

type GetUserRow struct {
	Id        sql.NullInt64
	Name      sql.NullString
	CreatedAt sql.NullTime
}

const getUser = `SELECT id, name, created_at
FROM users WHERE id = ? LIMIT 1`

func GetUser(db *sql.DB, params GetUserParams) ([]GetUserRow, error) {
	rows, err := db.Query(getUser, params.ID)
	if err != nil {
		return nil, fmt.Errorf("GetUser: %v", err)
	}
	defer rows.Close()
	var result []GetUserRow
	for rows.Next() {
		var r GetUserRow
		if err := rows.Scan(&r.Id, &r.Name, &r.CreatedAt); err != nil {
			return nil, fmt.Errorf("GetUser: %v", err)
		}
		result = append(result, r)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("GetUser: %v", err)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("GetUser: %v", err)
	}
	return result, nil
}
