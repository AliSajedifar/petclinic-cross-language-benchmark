package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"petclinic-go/internal/seed"
	"petclinic-go/internal/services"
)

type contractEnvironment struct {
	database *sql.DB
	mux      *http.ServeMux
	owners   *services.OwnerService
	pets     *services.PetService
	visits   *services.VisitService
	vets     *services.VetService
}

func newContractEnvironment(t *testing.T) *contractEnvironment {
	t.Helper()
	mux, database := newTestApp(t)
	if err := seed.Reset(database); err != nil {
		t.Fatalf("reset frozen seed: %v", err)
	}
	clock := services.NewFixedClock(time.Date(2026, time.September, 4, 12, 0, 0, 0, time.UTC))
	return &contractEnvironment{
		database: database,
		mux:      mux,
		owners:   services.NewOwnerService(database, clock),
		pets:     services.NewPetService(database, clock),
		visits:   services.NewVisitService(database, clock),
		vets:     services.NewVetService(database, clock),
	}
}

func TestControlledCoreContractV1(t *testing.T) {
	cases := []struct {
		id  string
		run func(*testing.T, *contractEnvironment)
	}{
		{"TC-01", runTC01},
		{"TC-02", runTC02},
		{"TC-03", runTC03},
		{"TC-04", runTC04},
		{"TC-05", runTC05},
		{"TC-06", runTC06},
		{"TC-07", runTC07},
		{"TC-08", runTC08},
		{"TC-09", runTC09},
		{"TC-10", runTC10},
		{"TC-11", runTC11},
		{"TC-12", runTC12},
		{"TC-13", runTC13},
		{"TC-14", runTC14},
		{"TC-15", runTC15},
		{"TC-16", runTC16},
		{"TC-17", runTC17},
		{"TC-18", runTC18},
		{"TC-19", runTC19},
		{"TC-20", runTC20},
	}
	if len(cases) != 20 {
		t.Fatalf("expected 20 contract rows, got %d", len(cases))
	}
	for _, testCase := range cases {
		t.Run(testCase.id, func(t *testing.T) {
			testCase.run(t, newContractEnvironment(t))
		})
	}
}

func requireCategory(t *testing.T, got, want services.Category) {
	t.Helper()
	if got != want {
		t.Fatalf("category: got %s, want %s", got, want)
	}
}

func idsOfOwners(result services.OwnerPageResult) []int64 {
	ids := make([]int64, len(result.Items))
	for index, owner := range result.Items {
		ids[index] = owner.ID
	}
	return ids
}

func idsOfVets(result services.VetPageResult) []int64 {
	ids := make([]int64, len(result.Items))
	for index, vet := range result.Items {
		ids[index] = vet.ID
	}
	return ids
}

func rowCount(t *testing.T, database *sql.DB, table string) int {
	t.Helper()
	var count int
	if err := database.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&count); err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	return count
}

func queryRows(t *testing.T, database *sql.DB, query string, args ...any) [][]string {
	t.Helper()
	rows, err := database.Query(query, args...)
	if err != nil {
		t.Fatalf("query canonical rows: %v", err)
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		t.Fatal(err)
	}
	result := make([][]string, 0)
	for rows.Next() {
		values := make([]any, len(columns))
		destinations := make([]any, len(columns))
		for index := range values {
			destinations[index] = &values[index]
		}
		if err := rows.Scan(destinations...); err != nil {
			t.Fatal(err)
		}
		formatted := make([]string, len(values))
		for index, value := range values {
			if date, ok := value.(time.Time); ok {
				formatted[index] = date.UTC().Format("2006-01-02")
			} else if raw, ok := value.([]byte); ok {
				formatted[index] = string(raw)
			} else {
				formatted[index] = fmt.Sprint(value)
			}
		}
		result = append(result, formatted)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return result
}

func canonicalState(t *testing.T, database *sql.DB) string {
	t.Helper()
	return stateFromQueries(t, database, []string{
		"SELECT id, name FROM pet_types ORDER BY id",
		"SELECT id, name FROM specialties ORDER BY id",
		"SELECT id, first_name, last_name FROM vets ORDER BY id",
		"SELECT vet_id, specialty_id FROM vet_specialties ORDER BY vet_id, specialty_id",
		"SELECT id, first_name, last_name, address, city, telephone FROM owners ORDER BY id",
		"SELECT id, owner_id, name, birth_date, type_id FROM pets ORDER BY id",
		"SELECT id, pet_id, visit_date, description FROM visits ORDER BY id",
	})
}

func canonicalStateExcept(t *testing.T, database *sql.DB, table string, id int64) string {
	t.Helper()
	ownerQuery := "SELECT id, first_name, last_name, address, city, telephone FROM owners ORDER BY id"
	petQuery := "SELECT id, owner_id, name, birth_date, type_id FROM pets ORDER BY id"
	visitQuery := "SELECT id, pet_id, visit_date, description FROM visits ORDER BY id"
	if table == "owners" {
		ownerQuery = "SELECT id, first_name, last_name, address, city, telephone FROM owners WHERE id <> " + fmt.Sprint(id) + " ORDER BY id"
	}
	if table == "pets" {
		petQuery = "SELECT id, owner_id, name, birth_date, type_id FROM pets WHERE id <> " + fmt.Sprint(id) + " ORDER BY id"
	}
	if table == "visits" {
		visitQuery = "SELECT id, pet_id, visit_date, description FROM visits WHERE id <> " + fmt.Sprint(id) + " ORDER BY id"
	}
	return stateFromQueries(t, database, []string{
		"SELECT id, name FROM pet_types ORDER BY id",
		"SELECT id, name FROM specialties ORDER BY id",
		"SELECT id, first_name, last_name FROM vets ORDER BY id",
		"SELECT vet_id, specialty_id FROM vet_specialties ORDER BY vet_id, specialty_id",
		ownerQuery,
		petQuery,
		visitQuery,
	})
}

func stateFromQueries(t *testing.T, database *sql.DB, queries []string) string {
	t.Helper()
	var state strings.Builder
	for _, query := range queries {
		encoded, err := json.Marshal(queryRows(t, database, query))
		if err != nil {
			t.Fatal(err)
		}
		state.Write(encoded)
		state.WriteByte('\n')
	}
	return state.String()
}

func requireEqual[T any](t *testing.T, got, want T) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func requireUnchanged(t *testing.T, before string, database *sql.DB) {
	t.Helper()
	after := canonicalState(t, database)
	if after != before {
		t.Fatalf("canonical state mutated on non-success\nbefore=%s\nafter=%s", before, after)
	}
}
