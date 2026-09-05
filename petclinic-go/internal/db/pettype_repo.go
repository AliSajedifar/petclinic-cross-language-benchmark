package db

import (
	"database/sql"

	"petclinic-go/internal/models"
)

func FindAllPetTypes(dbc *sql.DB) ([]*models.PetType, error) {
	rows, err := dbc.Query("SELECT id, name FROM pet_types ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*models.PetType
	for rows.Next() {
		t := &models.PetType{}
		if err := rows.Scan(&t.ID, &t.Name); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func FindPetTypeByID(dbc *sql.DB, id int64) (*models.PetType, error) {
	t := &models.PetType{}
	err := dbc.QueryRow("SELECT id, name FROM pet_types WHERE id = ?", id).Scan(&t.ID, &t.Name)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return t, nil
}
