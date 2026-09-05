package db

import (
	"database/sql"
	"strings"

	"petclinic-go/internal/models"
)

func scanOwner(dbc *sql.DB, row *sql.Row) (*models.Owner, error) {
	o := &models.Owner{}
	err := row.Scan(&o.ID, &o.FirstName, &o.LastName, &o.Address, &o.City, &o.Telephone)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	pets, err := findPetsForOwner(dbc, o.ID)
	if err != nil {
		return nil, err
	}
	o.Pets = pets
	return o, nil
}

func FindOwnerByID(dbc *sql.DB, id int64) (*models.Owner, error) {
	row := dbc.QueryRow(
		"SELECT id, first_name, last_name, address, city, telephone FROM owners WHERE id = ?", id,
	)
	return scanOwner(dbc, row)
}

func SaveOwner(dbc *sql.DB, o *models.Owner) error {
	if o.IsNew() {
		res, err := dbc.Exec(
			"INSERT INTO owners (first_name, last_name, address, city, telephone) VALUES (?, ?, ?, ?, ?)",
			o.FirstName, o.LastName, o.Address, o.City, o.Telephone,
		)
		if err != nil {
			return err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		o.ID = id
		return nil
	}
	_, err := dbc.Exec(
		"UPDATE owners SET first_name = ?, last_name = ?, address = ?, city = ?, telephone = ? WHERE id = ?",
		o.FirstName, o.LastName, o.Address, o.City, o.Telephone, o.ID,
	)
	return err
}

func ownersFromRows(dbc *sql.DB, rows *sql.Rows) ([]*models.Owner, error) {
	defer rows.Close()
	var out []*models.Owner
	for rows.Next() {
		o := &models.Owner{}
		if err := rows.Scan(&o.ID, &o.FirstName, &o.LastName, &o.Address, &o.City, &o.Telephone); err != nil {
			return nil, err
		}
		pets, err := findPetsForOwner(dbc, o.ID)
		if err != nil {
			return nil, err
		}
		o.Pets = pets
		out = append(out, o)
	}
	return out, rows.Err()
}

func FindByLastNameStartingWith(dbc *sql.DB, lastName string, page, pageSize int) ([]*models.Owner, int, error) {
	escaped := strings.NewReplacer(
		`\`, `\\`,
		`%`, `\%`,
		`_`, `\_`,
	).Replace(lastName)
	pattern := escaped + "%"

	var total int
	if err := dbc.QueryRow(
		`SELECT COUNT(*) FROM owners WHERE last_name COLLATE NOCASE LIKE ? ESCAPE '\'`, pattern,
	).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := dbc.Query(
		`SELECT id, first_name, last_name, address, city, telephone
		 FROM owners
		 WHERE last_name COLLATE NOCASE LIKE ? ESCAPE '\'
		 ORDER BY last_name, first_name, id LIMIT ? OFFSET ?`,
		pattern, pageSize, (page-1)*pageSize,
	)
	if err != nil {
		return nil, 0, err
	}
	owners, err := ownersFromRows(dbc, rows)
	return owners, total, err
}

func FindAllOwners(dbc *sql.DB, page, pageSize int) ([]*models.Owner, int, error) {
	var total int
	if err := dbc.QueryRow("SELECT COUNT(*) FROM owners").Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := dbc.Query(
		"SELECT id, first_name, last_name, address, city, telephone FROM owners ORDER BY last_name, first_name, id LIMIT ? OFFSET ?",
		pageSize, (page-1)*pageSize,
	)
	if err != nil {
		return nil, 0, err
	}
	owners, err := ownersFromRows(dbc, rows)
	return owners, total, err
}
