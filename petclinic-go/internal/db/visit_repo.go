package db

import (
	"database/sql"

	"petclinic-go/internal/models"
)

// findVisitsForPet mirrors Pet.getVisits(): @OrderBy("date ASC") - oldest first.
func findVisitsForPet(dbc *sql.DB, petID int64) ([]*models.Visit, error) {
	rows, err := dbc.Query(
		"SELECT id, visit_date, description, pet_id FROM visits WHERE pet_id = ? ORDER BY visit_date, id",
		petID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*models.Visit
	for rows.Next() {
		v := &models.Visit{}
		if err := rows.Scan(&v.ID, &v.VisitDate, &v.Description, &v.PetID); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func SaveVisit(dbc *sql.DB, v *models.Visit) error {
	if v.IsNew() {
		res, err := dbc.Exec(
			"INSERT INTO visits (visit_date, description, pet_id) VALUES (?, ?, ?)",
			v.VisitDate, v.Description, v.PetID,
		)
		if err != nil {
			return err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		v.ID = id
		return nil
	}
	_, err := dbc.Exec(
		"UPDATE visits SET visit_date = ?, description = ?, pet_id = ? WHERE id = ?",
		v.VisitDate, v.Description, v.PetID, v.ID,
	)
	return err
}
