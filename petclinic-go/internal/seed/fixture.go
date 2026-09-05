package seed

import "database/sql"

type namedRow struct {
	id   int64
	name string
}

type vetRow struct {
	id        int64
	firstName string
	lastName  string
}

type relationRow struct {
	leftID  int64
	rightID int64
}

type ownerRow struct {
	id        int64
	firstName string
	lastName  string
	address   string
	city      string
	telephone string
}

type petRow struct {
	id        int64
	name      string
	birthDate string
	petTypeID int64
	ownerID   int64
}

type visitRow struct {
	id          int64
	petID       int64
	date        string
	description string
}

var petTypes = []namedRow{
	{1, "cat"},
	{2, "dog"},
	{3, "lizard"},
	{4, "snake"},
	{5, "bird"},
	{6, "hamster"},
}

var specialties = []namedRow{
	{1, "radiology"},
	{2, "surgery"},
	{3, "dentistry"},
}

var vets = []vetRow{
	{1, "James", "Carter"},
	{2, "Helen", "Leary"},
	{3, "Linda", "Douglas"},
	{4, "Rafael", "Ortega"},
	{5, "Henry", "Stevens"},
	{6, "Sharon", "Jenkins"},
}

var vetSpecialties = []relationRow{
	{2, 1},
	{3, 2},
	{3, 3},
	{4, 2},
	{5, 1},
}

var owners = []ownerRow{
	{1, "George", "Franklin", "110 W. Liberty St.", "Madison", "6085551023"},
	{2, "Betty", "Davis", "638 Cardinal Ave.", "Sun Prairie", "6085551749"},
	{3, "Eduardo", "Rodriquez", "2693 Commerce St.", "McFarland", "6085558763"},
	{4, "Harold", "Davis", "563 Friendly St.", "Windsor", "6085553198"},
	{5, "Peter", "McTavish", "2387 S. Fair Way", "Madison", "6085552765"},
	{6, "Jean", "Coleman", "105 N. Lake St.", "Monona", "6085552654"},
	{7, "Jeff", "Black", "1450 Oak Blvd.", "Monona", "6085555387"},
	{8, "Maria", "Escobito", "345 Maple St.", "Madison", "6085557683"},
	{9, "David", "Schroeder", "2749 Blackhawk Trail", "Madison", "6085559435"},
	{10, "Carlos", "Estaban", "2335 Independence La.", "Waunakee", "6085555487"},
}

var pets = []petRow{
	{1, "Leo", "2010-09-07", 1, 1},
	{2, "Basil", "2012-08-06", 6, 2},
	{3, "Rosy", "2011-04-17", 2, 3},
	{4, "Jewel", "2010-03-07", 2, 3},
	{5, "Iggy", "2010-11-30", 3, 4},
	{6, "George", "2010-01-20", 4, 5},
	{7, "Samantha", "2012-09-04", 1, 6},
	{8, "Max", "2012-09-04", 1, 6},
	{9, "Lucky", "2011-08-06", 5, 7},
	{10, "Mulligan", "2007-02-24", 2, 8},
	{11, "Freddy", "2010-03-09", 5, 9},
	{12, "Lucky", "2010-06-24", 2, 10},
	{13, "Sly", "2012-06-08", 1, 10},
}

var visits = []visitRow{
	{1, 7, "2013-01-01", "rabies shot"},
	{2, 8, "2013-01-02", "rabies shot"},
	{3, 8, "2013-01-03", "neutered"},
	{4, 7, "2013-01-04", "spayed"},
}

func Reset(database *sql.DB) error {
	tx, err := database.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, table := range []string{
		"visits", "pets", "vet_specialties", "owners", "vets", "specialties", "pet_types",
	} {
		if _, err := tx.Exec("DELETE FROM " + table); err != nil {
			return err
		}
	}
	if _, err := tx.Exec("DELETE FROM sqlite_sequence"); err != nil {
		return err
	}
	for _, row := range petTypes {
		if _, err := tx.Exec("INSERT INTO pet_types (id, name) VALUES (?, ?)", row.id, row.name); err != nil {
			return err
		}
	}
	for _, row := range specialties {
		if _, err := tx.Exec("INSERT INTO specialties (id, name) VALUES (?, ?)", row.id, row.name); err != nil {
			return err
		}
	}
	for _, row := range vets {
		if _, err := tx.Exec(
			"INSERT INTO vets (id, first_name, last_name) VALUES (?, ?, ?)",
			row.id, row.firstName, row.lastName,
		); err != nil {
			return err
		}
	}
	for _, row := range vetSpecialties {
		if _, err := tx.Exec(
			"INSERT INTO vet_specialties (vet_id, specialty_id) VALUES (?, ?)",
			row.leftID, row.rightID,
		); err != nil {
			return err
		}
	}
	for _, row := range owners {
		if _, err := tx.Exec(
			"INSERT INTO owners (id, first_name, last_name, address, city, telephone) VALUES (?, ?, ?, ?, ?, ?)",
			row.id, row.firstName, row.lastName, row.address, row.city, row.telephone,
		); err != nil {
			return err
		}
	}
	for _, row := range pets {
		if _, err := tx.Exec(
			"INSERT INTO pets (id, name, birth_date, type_id, owner_id) VALUES (?, ?, ?, ?, ?)",
			row.id, row.name, row.birthDate, row.petTypeID, row.ownerID,
		); err != nil {
			return err
		}
	}
	for _, row := range visits {
		if _, err := tx.Exec(
			"INSERT INTO visits (id, visit_date, description, pet_id) VALUES (?, ?, ?, ?)",
			row.id, row.date, row.description, row.petID,
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}
