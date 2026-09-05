package db

import (
	"database/sql"

	"petclinic-go/internal/models"
)

func findSpecialtiesForVet(dbc *sql.DB, vetID int64) ([]*models.Specialty, error) {
	rows, err := dbc.Query(`
		SELECT s.id, s.name FROM specialties s
		JOIN vet_specialties vs ON vs.specialty_id = s.id
		WHERE vs.vet_id = ? ORDER BY s.name, s.id`, vetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*models.Specialty
	for rows.Next() {
		s := &models.Specialty{}
		if err := rows.Scan(&s.ID, &s.Name); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
