package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"petclinic-go/internal/services"
)

// Supplementary regressions; canonical TC-01 through TC-20 remain unchanged.
func TestReadinessR01CreatedPetIdentity(t *testing.T) {
	env := newContractEnvironment(t)
	before := canonicalState(t, env.database)
	result, err := env.pets.CreatePet(4, services.PetInput{Name: "\u0131ggy", BirthDate: "2020-01-01", PetTypeID: 1})
	if err != nil {
		t.Fatal(err)
	}
	requireCategory(t, result.Category, services.Success)
	if result.Pet == nil {
		t.Fatal("SUCCESS omitted the created Pet")
	}
	want := []string{"14", "4", "\u0131ggy", "2020-01-01", "1"}
	requireEqual(t, []string{fmt.Sprint(result.Pet.ID), fmt.Sprint(result.Pet.OwnerID), result.Pet.Name, result.Pet.BirthDate, fmt.Sprint(result.Pet.TypeID)}, want)
	requireEqual(t, canonicalState(t, env.database), readinessExpectedState(t, before, 5, want, false))
}

func TestReadinessR02PaddedText(t *testing.T) {
	for _, operation := range []string{"pet_create", "pet_update", "owner_create", "owner_update"} {
		for _, transport := range []string{"service", "http"} {
			t.Run(operation+"/"+transport, func(t *testing.T) {
				// Each service/HTTP variant has an independent database and seed reset.
				env := newContractEnvironment(t)
				before := canonicalState(t, env.database)
				padding := strings.Repeat(" ", 15)
				update := strings.HasSuffix(operation, "update")
				isPet := strings.HasPrefix(operation, "pet")
				tableIndex := 4
				id := int64(11)
				path := "/owners/new"
				location := "/owners/11"
				if isPet {
					tableIndex, id, path, location = 5, 14, "/owners/1/pets/new", "/owners/1"
				}
				if update {
					id, path, location = 1, "/owners/1/edit", "/owners/1"
					if isPet {
						path = "/owners/1/pets/1/edit"
					}
				}
				want := []string{fmt.Sprint(id), "Alice", "Zephyr", "1 Main St.", "Madison", "6085550000"}
				form := url.Values{"firstName": {padding + "Alice" + padding}, "lastName": {"Zephyr"}, "address": {"1 Main St."}, "city": {"Madison"}, "telephone": {"6085550000"}}
				if isPet {
					want = []string{fmt.Sprint(id), "1", "Nova", "2020-01-01", "1"}
					form = url.Values{"name": {padding + "Nova" + padding}, "birth_date": {"2020-01-01"}, "type_id": {"1"}}
				}
				if transport == "http" {
					response := doPost(env.mux, path, form)
					requireEqual(t, response.Code, http.StatusFound)
					requireEqual(t, response.Header().Get("Location"), location)
				} else if isPet {
					input := services.PetInput{Name: padding + "Nova" + padding, BirthDate: "2020-01-01", PetTypeID: 1}
					var result services.PetResult
					var err error
					if update {
						result, err = env.pets.UpdatePet(1, 1, input)
					} else {
						result, err = env.pets.CreatePet(1, input)
					}
					if err != nil {
						t.Fatal(err)
					}
					requireCategory(t, result.Category, services.Success)
					if result.Pet == nil {
						t.Fatal("SUCCESS omitted Pet")
					}
					requireEqual(t, []string{fmt.Sprint(result.Pet.ID), fmt.Sprint(result.Pet.OwnerID), result.Pet.Name, result.Pet.BirthDate, fmt.Sprint(result.Pet.TypeID)}, want)
				} else {
					input := services.OwnerInput{FirstName: padding + "Alice" + padding, LastName: "Zephyr", Address: "1 Main St.", City: "Madison", Telephone: "6085550000"}
					var result services.OwnerResult
					var err error
					if update {
						result, err = env.owners.UpdateOwner(1, input)
					} else {
						result, err = env.owners.CreateOwner(input)
					}
					if err != nil {
						t.Fatal(err)
					}
					requireCategory(t, result.Category, services.Success)
					if result.Owner == nil {
						t.Fatal("SUCCESS omitted Owner")
					}
					requireEqual(t, []string{fmt.Sprint(result.Owner.ID), result.Owner.FirstName, result.Owner.LastName, result.Owner.Address, result.Owner.City, result.Owner.Telephone}, want)
				}
				requireEqual(t, canonicalState(t, env.database), readinessExpectedState(t, before, tableIndex, want, update))
			})
		}
	}
}

func readinessExpectedState(t *testing.T, before string, tableIndex int, target []string, update bool) string {
	t.Helper()
	tables := strings.Split(strings.TrimSuffix(before, "\n"), "\n")
	var rows [][]string
	if err := json.Unmarshal([]byte(tables[tableIndex]), &rows); err != nil {
		t.Fatal(err)
	}
	if update {
		found := false
		for index, row := range rows {
			if row[0] == target[0] {
				rows[index], found = target, true
			}
		}
		if !found {
			t.Fatal("expected updated target absent from pre-state")
		}
	} else {
		rows = append(rows, target)
	}
	encoded, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	tables[tableIndex] = string(encoded)
	return strings.Join(tables, "\n") + "\n"
}
