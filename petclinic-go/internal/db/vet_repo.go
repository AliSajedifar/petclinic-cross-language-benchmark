package db

import (
	"database/sql"

	"petclinic-go/internal/models"
)

func vetsFromRows(dbc *sql.DB, rows *sql.Rows) ([]*models.Vet, error) {
	defer rows.Close()
	var out []*models.Vet
	for rows.Next() {
		v := &models.Vet{}
		if err := rows.Scan(&v.ID, &v.FirstName, &v.LastName); err != nil {
			return nil, err
		}
		specs, err := findSpecialtiesForVet(dbc, v.ID)
		if err != nil {
			return nil, err
		}
		v.Specialties = specs
		out = append(out, v)
	}
	return out, rows.Err()
}

func FindAllVets(dbc *sql.DB, page, pageSize int) ([]*models.Vet, int, error) {
	var total int
	if err := dbc.QueryRow("SELECT COUNT(*) FROM vets").Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := dbc.Query(
		"SELECT id, first_name, last_name FROM vets ORDER BY last_name, first_name, id LIMIT ? OFFSET ?",
		pageSize, (page-1)*pageSize,
	)
	if err != nil {
		return nil, 0, err
	}
	vets, err := vetsFromRows(dbc, rows)
	return vets, total, err
}

// FindAllVetsUnpaginated mirrors VetController.showResourcesVetList: the
// whole list, unpaginated.
func FindAllVetsUnpaginated(dbc *sql.DB) ([]*models.Vet, error) {
	rows, err := dbc.Query("SELECT id, first_name, last_name FROM vets ORDER BY last_name, first_name, id")
	if err != nil {
		return nil, err
	}
	return vetsFromRows(dbc, rows)
}
