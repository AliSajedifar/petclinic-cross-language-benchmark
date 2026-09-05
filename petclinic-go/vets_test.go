package main

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"
)

func TestVetsHTMLShowsList(t *testing.T) {
	mux, database := newTestApp(t)
	res, err := database.Exec("INSERT INTO vets (first_name, last_name) VALUES ('Helen', 'Leary')")
	if err != nil {
		t.Fatal(err)
	}
	vetID, _ := res.LastInsertId()
	res, err = database.Exec("INSERT INTO specialties (name) VALUES ('radiology')")
	if err != nil {
		t.Fatal(err)
	}
	specID, _ := res.LastInsertId()
	database.Exec("INSERT INTO vet_specialties (vet_id, specialty_id) VALUES (?, ?)", vetID, specID)

	rec := doGet(mux, "/vets.html")
	if rec.Code != 200 {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Helen Leary") || !strings.Contains(rec.Body.String(), "radiology") {
		t.Fatal("vet or specialty not shown")
	}
}

func TestVetsJSONShape(t *testing.T) {
	mux, database := newTestApp(t)
	res, _ := database.Exec("INSERT INTO vets (first_name, last_name) VALUES ('Linda', 'Douglas')")
	vetID, _ := res.LastInsertId()
	res, _ = database.Exec("INSERT INTO specialties (name) VALUES ('surgery')")
	surgeryID, _ := res.LastInsertId()
	res, _ = database.Exec("INSERT INTO specialties (name) VALUES ('dentistry')")
	dentistryID, _ := res.LastInsertId()
	database.Exec("INSERT INTO vet_specialties (vet_id, specialty_id) VALUES (?, ?)", vetID, surgeryID)
	database.Exec("INSERT INTO vet_specialties (vet_id, specialty_id) VALUES (?, ?)", vetID, dentistryID)

	rec := doGet(mux, "/vets")
	var parsed struct {
		VetList []struct {
			LastName    string `json:"lastName"`
			Specialties []struct {
				ID   int64  `json:"id"`
				Name string `json:"name"`
			} `json:"specialties"`
		} `json:"vetList"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &parsed); err != nil {
		t.Fatalf("invalid JSON: %v, body: %s", err, rec.Body.String())
	}
	found := false
	for _, v := range parsed.VetList {
		if v.LastName == "Douglas" {
			found = true
			if len(v.Specialties) != 2 {
				t.Fatalf("expected 2 specialty objects, got %v", v.Specialties)
			}
		}
	}
	if !found {
		t.Fatal("Douglas not found in vetList")
	}
}

func TestVetsHTMLPaginatesAtFivePerPage(t *testing.T) {
	mux, database := newTestApp(t)
	for i := 0; i < 7; i++ {
		database.Exec("INSERT INTO vets (first_name, last_name) VALUES (?, ?)", "Vet"+strconv.Itoa(i), "Last"+strconv.Itoa(i))
	}
	rec := doGet(mux, "/vets.html")
	if !strings.Contains(rec.Body.String(), "Page 1 of 2") {
		t.Fatalf("expected pagination, body: %s", rec.Body.String())
	}
	rec2 := doGet(mux, "/vets.html?page=2")
	if !strings.Contains(rec2.Body.String(), "Page 2 of 2") {
		t.Fatalf("expected page 2 pagination, body: %s", rec2.Body.String())
	}
}

func TestVetsJSONPaginatesAtFivePerPage(t *testing.T) {
	mux, database := newTestApp(t)
	for i := 0; i < 7; i++ {
		database.Exec("INSERT INTO vets (first_name, last_name) VALUES (?, ?)", "Vet"+strconv.Itoa(i), "Last"+strconv.Itoa(i))
	}
	rec := doGet(mux, "/vets")
	var parsed struct {
		VetList []struct{} `json:"vetList"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &parsed); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(parsed.VetList) != 5 {
		t.Fatalf("expected the first page of 5 vets, got %d", len(parsed.VetList))
	}
}
