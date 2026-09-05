package main

import (
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"petclinic-go/internal/services"
)

func runTC01(t *testing.T, env *contractEnvironment) {
	before := canonicalState(t, env.database)
	result, err := env.owners.SearchOwners("Fran", 1)
	if err != nil {
		t.Fatal(err)
	}
	requireCategory(t, result.Category, services.Success)
	requireEqual(t, idsOfOwners(result), []int64{1})
	if result.TotalItems != 1 || result.Page != 1 || result.PageSize != 5 || result.TotalPages != 1 {
		t.Fatalf("unexpected page metadata: %#v", result)
	}
	requireUnchanged(t, before, env.database)
}

func runTC02(t *testing.T, env *contractEnvironment) {
	before := canonicalState(t, env.database)
	for _, prefix := range []string{"%", "_", `\`} {
		result, err := env.owners.SearchOwners(prefix, 1)
		if err != nil {
			t.Fatal(err)
		}
		requireCategory(t, result.Category, services.Success)
		if len(result.Items) != 0 {
			t.Fatalf("literal prefix %q unexpectedly matched IDs %v", prefix, idsOfOwners(result))
		}
	}
	requireUnchanged(t, before, env.database)
}

func runTC03(t *testing.T, env *contractEnvironment) {
	before := canonicalState(t, env.database)
	want := [][]int64{{7, 6, 2, 4, 8}, {10, 1, 5, 3, 9}, {}}
	firstRun := make([][]int64, 0, 3)
	for page := 1; page <= 3; page++ {
		result, err := env.owners.SearchOwners("", page)
		if err != nil {
			t.Fatal(err)
		}
		requireCategory(t, result.Category, services.Success)
		requireEqual(t, idsOfOwners(result), want[page-1])
		if result.TotalItems != 10 || result.PageSize != 5 || result.TotalPages != 2 || result.Page != page {
			t.Fatalf("page %d metadata: %#v", page, result)
		}
		firstRun = append(firstRun, idsOfOwners(result))
	}
	secondRun := make([][]int64, 0, 3)
	for page := 1; page <= 3; page++ {
		result, err := env.owners.SearchOwners("", page)
		if err != nil {
			t.Fatal(err)
		}
		secondRun = append(secondRun, idsOfOwners(result))
	}
	if !reflect.DeepEqual(firstRun, secondRun) {
		t.Fatalf("pagination changed between runs: %v != %v", firstRun, secondRun)
	}
	requireUnchanged(t, before, env.database)
}

func runTC04(t *testing.T, env *contractEnvironment) {
	before := canonicalState(t, env.database)
	result, err := env.owners.CreateOwner(services.OwnerInput{
		FirstName: "  Alice  ", LastName: "Zephyr", Address: "  1 Main St.  ",
		City: "Madison", Telephone: "6085550000",
	})
	if err != nil {
		t.Fatal(err)
	}
	requireCategory(t, result.Category, services.Success)
	if rowCount(t, env.database, "owners") != 11 {
		t.Fatal("successful create did not add exactly one Owner")
	}
	want := []string{"11", "Alice", "Zephyr", "1 Main St.", "Madison", "6085550000"}
	requireEqual(t, queryRows(t, env.database,
		"SELECT id, first_name, last_name, address, city, telephone FROM owners WHERE id = 11"), [][]string{want})
	if canonicalStateExcept(t, env.database, "owners", 11) != before {
		t.Fatal("Owner create changed another canonical row")
	}
}

func runTC05(t *testing.T, env *contractEnvironment) {
	otherRows := canonicalStateExcept(t, env.database, "owners", 1)
	result, err := env.owners.UpdateOwner(1, services.OwnerInput{
		FirstName: "George", LastName: "Franklin", Address: "111 Liberty St.",
		City: "Madison", Telephone: "6085551023",
	})
	if err != nil {
		t.Fatal(err)
	}
	requireCategory(t, result.Category, services.Success)
	if rowCount(t, env.database, "owners") != 10 {
		t.Fatal("Owner update changed row count")
	}
	want := [][]string{{"1", "George", "Franklin", "111 Liberty St.", "Madison", "6085551023"}}
	requireEqual(t, queryRows(t, env.database,
		"SELECT id, first_name, last_name, address, city, telephone FROM owners WHERE id = 1"), want)
	if canonicalStateExcept(t, env.database, "owners", 1) != otherRows {
		t.Fatal("Owner update changed another canonical row")
	}
}

func runTC06(t *testing.T, env *contractEnvironment) {
	before := canonicalState(t, env.database)
	result, err := env.owners.CreateOwner(services.OwnerInput{
		FirstName: "Alice", LastName: "Zephyr", Address: "1 Main St.",
		City: "Madison", Telephone: "123456789٠",
	})
	if err != nil {
		t.Fatal(err)
	}
	requireCategory(t, result.Category, services.ValidationError)
	if result.Field != "telephone" || result.Owner != nil {
		t.Fatalf("unexpected validation result: %#v", result)
	}
	requireUnchanged(t, before, env.database)
}

func runTC07(t *testing.T, env *contractEnvironment) {
	before := canonicalState(t, env.database)
	ownerResult, err := env.owners.GetOwner(999)
	if err != nil {
		t.Fatal(err)
	}
	requireCategory(t, ownerResult.Category, services.NotFound)
	petResult, err := env.pets.UpdatePet(1, 999, services.PetInput{Name: "Ghost", BirthDate: "2020-01-01", PetTypeID: 1})
	if err != nil {
		t.Fatal(err)
	}
	requireCategory(t, petResult.Category, services.NotFound)
	visitResult, err := env.visits.CreateVisit(999, 1, services.VisitInput{Date: "2026-09-05", Description: "checkup"})
	if err != nil {
		t.Fatal(err)
	}
	requireCategory(t, visitResult.Category, services.NotFound)

	responses := []*http.Response{
		doGet(env.mux, "/owners/999").Result(),
		doPost(env.mux, "/owners/1/pets/999/edit", url.Values{
			"name": {"Ghost"}, "birth_date": {"2020-01-01"}, "type_id": {"1"},
		}).Result(),
		doPost(env.mux, "/owners/999/pets/1/visits/new", url.Values{
			"visit_date": {"2026-09-05"}, "description": {"checkup"},
		}).Result(),
	}
	for _, response := range responses {
		if response.StatusCode != http.StatusNotFound {
			t.Fatalf("missing resource status: got %d, want 404", response.StatusCode)
		}
		body, readErr := io.ReadAll(response.Body)
		response.Body.Close()
		if readErr != nil || !strings.Contains(string(body), "Resource not found.") {
			t.Fatalf("missing resource response was not generic: %q (%v)", body, readErr)
		}
	}
	requireUnchanged(t, before, env.database)
}

func runTC08(t *testing.T, env *contractEnvironment) {
	before := canonicalState(t, env.database)
	result, err := env.pets.CreatePet(1, services.PetInput{Name: "Nova", BirthDate: "2026-09-04", PetTypeID: 2})
	if err != nil {
		t.Fatal(err)
	}
	requireCategory(t, result.Category, services.Success)
	if rowCount(t, env.database, "pets") != 14 {
		t.Fatal("successful create did not add exactly one Pet")
	}
	want := [][]string{{"14", "1", "Nova", "2026-09-04", "2"}}
	requireEqual(t, queryRows(t, env.database,
		"SELECT id, owner_id, name, birth_date, type_id FROM pets WHERE id = 14"), want)
	if canonicalStateExcept(t, env.database, "pets", 14) != before {
		t.Fatal("Pet create changed another canonical row")
	}
}

func runTC09(t *testing.T, env *contractEnvironment) {
	otherRows := canonicalStateExcept(t, env.database, "pets", 1)
	result, err := env.pets.UpdatePet(1, 1, services.PetInput{Name: "lEO", BirthDate: "2010-09-07", PetTypeID: 1})
	if err != nil {
		t.Fatal(err)
	}
	requireCategory(t, result.Category, services.Success)
	if rowCount(t, env.database, "pets") != 13 {
		t.Fatal("Pet update changed row count")
	}
	want := [][]string{{"1", "1", "lEO", "2010-09-07", "1"}}
	requireEqual(t, queryRows(t, env.database,
		"SELECT id, owner_id, name, birth_date, type_id FROM pets WHERE id = 1"), want)
	if canonicalStateExcept(t, env.database, "pets", 1) != otherRows {
		t.Fatal("Pet update changed another canonical row")
	}
}

func runTC10(t *testing.T, env *contractEnvironment) {
	before := canonicalState(t, env.database)
	result, err := env.pets.UpdatePet(1, 2, services.PetInput{Name: "BasilAudit", BirthDate: "2012-08-06", PetTypeID: 6})
	if err != nil {
		t.Fatal(err)
	}
	requireCategory(t, result.Category, services.NotFound)
	if result.Pet != nil {
		t.Fatal("mismatch disclosed protected Pet data")
	}
	getResponse := doGet(env.mux, "/owners/1/pets/2/edit")
	postResponse := doPost(env.mux, "/owners/1/pets/2/edit", url.Values{
		"name": {"BasilAudit"}, "birth_date": {"2012-08-06"}, "type_id": {"6"},
	})
	for _, response := range []string{getResponse.Body.String(), postResponse.Body.String()} {
		if strings.Contains(response, "Basil") {
			t.Fatal("mismatch response disclosed protected Pet data")
		}
		if !strings.Contains(response, "Resource not found.") {
			t.Fatal("mismatch response was not generic")
		}
	}
	if getResponse.Code != 404 || postResponse.Code != 404 {
		t.Fatalf("mismatch statuses: GET=%d POST=%d", getResponse.Code, postResponse.Code)
	}
	requireUnchanged(t, before, env.database)
}
