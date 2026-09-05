package main

import (
	"mime"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"petclinic-go/internal/seed"
	"petclinic-go/internal/services"
)

func runTC11(t *testing.T, env *contractEnvironment) {
	before := canonicalState(t, env.database)
	result, err := env.pets.CreatePet(1, services.PetInput{Name: "lEO", BirthDate: "2020-01-01", PetTypeID: 1})
	if err != nil {
		t.Fatal(err)
	}
	requireCategory(t, result.Category, services.Conflict)
	if result.Field != "name" || result.Pet != nil || rowCount(t, env.database, "pets") != 13 {
		t.Fatalf("unexpected duplicate result: %#v", result)
	}
	requireUnchanged(t, before, env.database)
}

func runTC12(t *testing.T, env *contractEnvironment) {
	before := canonicalState(t, env.database)
	result, err := env.pets.CreatePet(1, services.PetInput{Name: "Nova", BirthDate: "2026-09-05", PetTypeID: 1})
	if err != nil {
		t.Fatal(err)
	}
	requireCategory(t, result.Category, services.ValidationError)
	if result.Field != "birthDate" || rowCount(t, env.database, "pets") != 13 {
		t.Fatalf("unexpected birth-date result: %#v", result)
	}
	requireUnchanged(t, before, env.database)
}

func runTC13(t *testing.T, env *contractEnvironment) {
	before := canonicalState(t, env.database)
	result, err := env.pets.CreatePet(1, services.PetInput{Name: "Nova", BirthDate: "2026-09-04", PetTypeID: 999})
	if err != nil {
		t.Fatal(err)
	}
	requireCategory(t, result.Category, services.ValidationError)
	if result.Field != "petTypeId" || rowCount(t, env.database, "pets") != 13 {
		t.Fatalf("unexpected PetType result: %#v", result)
	}
	requireUnchanged(t, before, env.database)
}

func runTC14(t *testing.T, env *contractEnvironment) {
	before := canonicalState(t, env.database)
	result, err := env.visits.CreateVisit(6, 7, services.VisitInput{Date: "2026-09-05", Description: "  checkup  "})
	if err != nil {
		t.Fatal(err)
	}
	requireCategory(t, result.Category, services.Success)
	if rowCount(t, env.database, "visits") != 5 {
		t.Fatal("successful create did not add exactly one Visit")
	}
	want := [][]string{{"5", "7", "2026-09-05", "checkup"}}
	requireEqual(t, queryRows(t, env.database,
		"SELECT id, pet_id, visit_date, description FROM visits WHERE id = 5"), want)
	if canonicalStateExcept(t, env.database, "visits", 5) != before {
		t.Fatal("Visit create changed another canonical row")
	}
}

func runTC15(t *testing.T, env *contractEnvironment) {
	before := canonicalState(t, env.database)
	result, err := env.visits.CreateVisit(6, 7, services.VisitInput{Date: "2026-09-04", Description: "checkup"})
	if err != nil {
		t.Fatal(err)
	}
	requireCategory(t, result.Category, services.ValidationError)
	if result.Field != "date" || result.Visit != nil || rowCount(t, env.database, "visits") != 4 {
		t.Fatalf("unexpected Visit date result: %#v", result)
	}
	requireUnchanged(t, before, env.database)
}

func runTC16(t *testing.T, env *contractEnvironment) {
	before := canonicalState(t, env.database)
	result, err := env.visits.CreateVisit(1, 2, services.VisitInput{Date: "2026-09-05", Description: "checkup"})
	if err != nil {
		t.Fatal(err)
	}
	requireCategory(t, result.Category, services.NotFound)
	if result.Visit != nil {
		t.Fatal("mismatch disclosed protected Visit/Pet data")
	}
	getResponse := doGet(env.mux, "/owners/1/pets/2/visits/new")
	postResponse := doPost(env.mux, "/owners/1/pets/2/visits/new", url.Values{
		"visit_date": {"2026-09-05"}, "description": {"checkup"},
	})
	if getResponse.Code != 404 || postResponse.Code != 404 {
		t.Fatalf("mismatch statuses: GET=%d POST=%d", getResponse.Code, postResponse.Code)
	}
	for _, body := range []string{getResponse.Body.String(), postResponse.Body.String()} {
		if strings.Contains(body, "Basil") {
			t.Fatal("mismatch response disclosed protected Pet data")
		}
		if !strings.Contains(body, "Resource not found.") {
			t.Fatal("mismatch response was not generic")
		}
	}
	if rowCount(t, env.database, "visits") != 4 {
		t.Fatal("mismatch changed Visit count")
	}
	requireUnchanged(t, before, env.database)
}

func runTC17(t *testing.T, env *contractEnvironment) {
	before := canonicalState(t, env.database)
	result, err := env.vets.ListVets(1)
	if err != nil {
		t.Fatal(err)
	}
	requireCategory(t, result.Category, services.Success)
	requireEqual(t, idsOfVets(result), []int64{1, 3, 6, 2, 4})
	if result.TotalItems != 6 || result.Page != 1 || result.PageSize != 5 || result.TotalPages != 2 {
		t.Fatalf("unexpected Vet page metadata: %#v", result)
	}
	requireEqual(t, []int64{result.Items[1].Specialties[0].ID, result.Items[1].Specialties[1].ID}, []int64{3, 2})

	response := doGet(env.mux, "/vets?page=1")
	if response.Code != http.StatusOK {
		t.Fatalf("GET /vets status: got %d", response.Code)
	}
	mediaType, _, err := mime.ParseMediaType(response.Header().Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		t.Fatalf("media type: %q (%v)", response.Header().Get("Content-Type"), err)
	}
	want := `{"vetList":[{"id":1,"firstName":"James","lastName":"Carter","specialties":[]},{"id":3,"firstName":"Linda","lastName":"Douglas","specialties":[{"id":3,"name":"dentistry"},{"id":2,"name":"surgery"}]},{"id":6,"firstName":"Sharon","lastName":"Jenkins","specialties":[]},{"id":2,"firstName":"Helen","lastName":"Leary","specialties":[{"id":1,"name":"radiology"}]},{"id":4,"firstName":"Rafael","lastName":"Ortega","specialties":[{"id":2,"name":"surgery"}]}]}` + "\n"
	if response.Body.String() != want {
		t.Fatalf("exact Vet JSON mismatch\ngot:  %s\nwant: %s", response.Body.String(), want)
	}
	requireUnchanged(t, before, env.database)
}

func runTC18(t *testing.T, env *contractEnvironment) {
	expected := []struct {
		table string
		query string
		rows  [][]string
	}{
		{"pet_types", "SELECT id, name FROM pet_types ORDER BY id", [][]string{
			{"1", "cat"}, {"2", "dog"}, {"3", "lizard"}, {"4", "snake"}, {"5", "bird"}, {"6", "hamster"},
		}},
		{"specialties", "SELECT id, name FROM specialties ORDER BY id", [][]string{
			{"1", "radiology"}, {"2", "surgery"}, {"3", "dentistry"},
		}},
		{"vets", "SELECT id, first_name, last_name FROM vets ORDER BY id", [][]string{
			{"1", "James", "Carter"}, {"2", "Helen", "Leary"}, {"3", "Linda", "Douglas"},
			{"4", "Rafael", "Ortega"}, {"5", "Henry", "Stevens"}, {"6", "Sharon", "Jenkins"},
		}},
		{"vet_specialties", "SELECT vet_id, specialty_id FROM vet_specialties ORDER BY vet_id, specialty_id", [][]string{
			{"2", "1"}, {"3", "2"}, {"3", "3"}, {"4", "2"}, {"5", "1"},
		}},
		{"owners", "SELECT id, first_name, last_name, address, city, telephone FROM owners ORDER BY id", [][]string{
			{"1", "George", "Franklin", "110 W. Liberty St.", "Madison", "6085551023"},
			{"2", "Betty", "Davis", "638 Cardinal Ave.", "Sun Prairie", "6085551749"},
			{"3", "Eduardo", "Rodriquez", "2693 Commerce St.", "McFarland", "6085558763"},
			{"4", "Harold", "Davis", "563 Friendly St.", "Windsor", "6085553198"},
			{"5", "Peter", "McTavish", "2387 S. Fair Way", "Madison", "6085552765"},
			{"6", "Jean", "Coleman", "105 N. Lake St.", "Monona", "6085552654"},
			{"7", "Jeff", "Black", "1450 Oak Blvd.", "Monona", "6085555387"},
			{"8", "Maria", "Escobito", "345 Maple St.", "Madison", "6085557683"},
			{"9", "David", "Schroeder", "2749 Blackhawk Trail", "Madison", "6085559435"},
			{"10", "Carlos", "Estaban", "2335 Independence La.", "Waunakee", "6085555487"},
		}},
		{"pets", "SELECT id, owner_id, name, birth_date, type_id FROM pets ORDER BY id", [][]string{
			{"1", "1", "Leo", "2010-09-07", "1"}, {"2", "2", "Basil", "2012-08-06", "6"},
			{"3", "3", "Rosy", "2011-04-17", "2"}, {"4", "3", "Jewel", "2010-03-07", "2"},
			{"5", "4", "Iggy", "2010-11-30", "3"}, {"6", "5", "George", "2010-01-20", "4"},
			{"7", "6", "Samantha", "2012-09-04", "1"}, {"8", "6", "Max", "2012-09-04", "1"},
			{"9", "7", "Lucky", "2011-08-06", "5"}, {"10", "8", "Mulligan", "2007-02-24", "2"},
			{"11", "9", "Freddy", "2010-03-09", "5"}, {"12", "10", "Lucky", "2010-06-24", "2"},
			{"13", "10", "Sly", "2012-06-08", "1"},
		}},
		{"visits", "SELECT id, pet_id, visit_date, description FROM visits ORDER BY id", [][]string{
			{"1", "7", "2013-01-01", "rabies shot"}, {"2", "8", "2013-01-02", "rabies shot"},
			{"3", "8", "2013-01-03", "neutered"}, {"4", "7", "2013-01-04", "spayed"},
		}},
	}
	for _, table := range expected {
		requireEqual(t, queryRows(t, env.database, table.query), table.rows)
		if rowCount(t, env.database, table.table) != len(table.rows) {
			t.Fatalf("%s row count mismatch", table.table)
		}
	}
	first := canonicalState(t, env.database)
	if err := seed.Reset(env.database); err != nil {
		t.Fatal(err)
	}
	if second := canonicalState(t, env.database); second != first {
		t.Fatal("second frozen reset was not identical")
	}
}

func runTC19(t *testing.T, env *contractEnvironment) {
	before := canonicalState(t, env.database)
	response := doPost(env.mux, "/owners/new", url.Values{
		"firstName": {"Alice"}, "lastName": {"Zephyr"}, "address": {"1 Main St."},
		"city": {"Madison"}, "telephone": {"6085550000"},
	})
	if response.Code != http.StatusFound || response.Header().Get("Location") != "/owners/11" {
		t.Fatalf("controlled write response: status=%d location=%q", response.Code, response.Header().Get("Location"))
	}
	if rowCount(t, env.database, "owners") != 11 {
		t.Fatal("tokenless owner write did not add one row")
	}
	want := [][]string{{"11", "Alice", "Zephyr", "1 Main St.", "Madison", "6085550000"}}
	requireEqual(t, queryRows(t, env.database,
		"SELECT id, first_name, last_name, address, city, telephone FROM owners WHERE id = 11"), want)
	if canonicalStateExcept(t, env.database, "owners", 11) != before {
		t.Fatal("tokenless Owner create changed another canonical row")
	}
}

func runTC20(t *testing.T, env *contractEnvironment) {
	before := canonicalState(t, env.database)
	response := doGet(env.mux, "/owners/")
	if response.Code != http.StatusNotFound {
		t.Fatalf("GET /owners/ status: got %d, want 404", response.Code)
	}
	requireUnchanged(t, before, env.database)
}
