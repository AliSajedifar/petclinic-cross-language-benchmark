package db

import (
	"database/sql"

	"petclinic-go/internal/models"
)

// findPetsForOwner mirrors Owner.getPets(): ordered by name.
func findPetsForOwner(dbc *sql.DB, ownerID int64) ([]*models.Pet, error) {
	rows, err := dbc.Query(
		"SELECT id, name, birth_date, type_id, owner_id FROM pets WHERE owner_id = ? ORDER BY name, id",
		ownerID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*models.Pet
	for rows.Next() {
		p := &models.Pet{}
		if err := rows.Scan(&p.ID, &p.Name, &p.BirthDate, &p.TypeID, &p.OwnerID); err != nil {
			return nil, err
		}
		petType, err := FindPetTypeByID(dbc, p.TypeID)
		if err != nil {
			return nil, err
		}
		p.Type = petType
		visits, err := findVisitsForPet(dbc, p.ID)
		if err != nil {
			return nil, err
		}
		p.Visits = visits
		out = append(out, p)
	}
	return out, rows.Err()
}

func FindPetByID(dbc *sql.DB, id int64) (*models.Pet, error) {
	p := &models.Pet{}
	err := dbc.QueryRow(
		"SELECT id, name, birth_date, type_id, owner_id FROM pets WHERE id = ?", id,
	).Scan(&p.ID, &p.Name, &p.BirthDate, &p.TypeID, &p.OwnerID)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	petType, err := FindPetTypeByID(dbc, p.TypeID)
	if err != nil {
		return nil, err
	}
	p.Type = petType
	return p, nil
}

func SavePet(dbc *sql.DB, p *models.Pet) error {
	if p.IsNew() {
		res, err := dbc.Exec(
			"INSERT INTO pets (name, birth_date, type_id, owner_id) VALUES (?, ?, ?, ?)",
			p.Name, p.BirthDate, p.TypeID, p.OwnerID,
		)
		if err != nil {
			return err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		p.ID = id
		return nil
	}
	_, err := dbc.Exec(
		"UPDATE pets SET name = ?, birth_date = ?, type_id = ? WHERE id = ?",
		p.Name, p.BirthDate, p.TypeID, p.ID,
	)
	return err
}
