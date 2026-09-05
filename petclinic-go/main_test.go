package main

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"petclinic-go/internal/db"
	"petclinic-go/internal/handlers"
	"petclinic-go/internal/models"
)

func newTestApp(t *testing.T) (*http.ServeMux, *sql.DB) {
	t.Helper()
	handlers.InitTemplates(templatesFS)
	database, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	return buildMux(database), database
}

func seedPetTypes(t *testing.T, database *sql.DB) (catID, dogID int64) {
	t.Helper()
	res, err := database.Exec("INSERT INTO pet_types (name) VALUES ('cat')")
	if err != nil {
		t.Fatal(err)
	}
	catID, _ = res.LastInsertId()
	res, err = database.Exec("INSERT INTO pet_types (name) VALUES ('dog')")
	if err != nil {
		t.Fatal(err)
	}
	dogID, _ = res.LastInsertId()
	return
}

func insertOwner(t *testing.T, database *sql.DB, first, last, address, city, phone string) int64 {
	t.Helper()
	res, err := database.Exec(
		"INSERT INTO owners (first_name, last_name, address, city, telephone) VALUES (?, ?, ?, ?, ?)",
		first, last, address, city, phone)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	return id
}

func insertPet(t *testing.T, database *sql.DB, name, birthDate string, typeID, ownerID int64) int64 {
	t.Helper()
	res, err := database.Exec(
		"INSERT INTO pets (name, birth_date, type_id, owner_id) VALUES (?, ?, ?, ?)",
		name, birthDate, typeID, ownerID)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	return id
}

func doGet(mux *http.ServeMux, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func doPost(mux *http.ServeMux, path string, form url.Values) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func today() string    { return "2026-09-04" }
func tomorrow() string { return "2026-09-05" }

func TestWelcomePageLoads(t *testing.T) {
	mux, _ := newTestApp(t)
	rec := doGet(mux, "/")
	if rec.Code != 200 {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Welcome to PetClinic") {
		t.Fatal("welcome text not found")
	}
}

func TestCreateOwnerViaForm(t *testing.T) {
	mux, _ := newTestApp(t)
	rec := doPost(mux, "/owners/new", url.Values{
		"first_name": {"Jean"}, "last_name": {"Coleman"}, "address": {"105 N. Lake St."},
		"city": {"Monona"}, "telephone": {"6085552654"},
	})
	if rec.Code != http.StatusFound {
		t.Fatalf("expected 302, got %d, body: %s", rec.Code, rec.Body.String())
	}
	details := doGet(mux, rec.Header().Get("Location"))
	if !strings.Contains(details.Body.String(), "Jean Coleman") {
		t.Fatal("owner not found on details page")
	}
}

func TestSearchIsPrefixMatchNotSubstring(t *testing.T) {
	mux, database := newTestApp(t)
	insertOwner(t, database, "Betty", "Davis", "638 Cardinal Ave.", "Sun Prairie", "6085551749")

	substring := doGet(mux, "/owners?lastName=avis")
	if strings.Contains(substring.Body.String(), "Betty Davis") {
		t.Fatal("substring search should NOT have matched")
	}

	prefix := doGet(mux, "/owners?lastName=Dav")
	if prefix.Code != http.StatusFound {
		t.Fatalf("expected redirect to the single match, got %d", prefix.Code)
	}
	details := doGet(mux, prefix.Header().Get("Location"))
	if !strings.Contains(details.Body.String(), "Betty Davis") {
		t.Fatal("prefix search should have matched")
	}
}

func TestOwnersListPaginatesAtFivePerPage(t *testing.T) {
	mux, database := newTestApp(t)
	for i := 0; i < 7; i++ {
		insertOwner(t, database, "O", "Z"+strconv.Itoa(i), "1 Main St.", "Madison", "6085550000")
	}
	rec := doGet(mux, "/owners")
	if !strings.Contains(rec.Body.String(), "Page 1 of 2") {
		t.Fatalf("expected pagination text, body: %s", rec.Body.String())
	}
}

func TestDuplicatePetNameRejectedCaseInsensitive(t *testing.T) {
	mux, database := newTestApp(t)
	catID, _ := seedPetTypes(t, database)
	ownerID := insertOwner(t, database, "Jean", "Coleman", "105 N. Lake St.", "Monona", "6085552654")
	insertPet(t, database, "Samantha", "2012-09-04", catID, ownerID)

	rec := doPost(mux, "/owners/"+strconv.FormatInt(ownerID, 10)+"/pets/new", url.Values{
		"name": {"samantha"}, "birth_date": {"2020-01-01"}, "type_id": {strconv.FormatInt(catID, 10)},
	})
	if rec.Code != 200 {
		t.Fatalf("expected 200 (re-rendered form), got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "already exists") {
		t.Fatal("expected duplicate-name error")
	}
	var count int
	database.QueryRow("SELECT COUNT(*) FROM pets WHERE owner_id = ?", ownerID).Scan(&count)
	if count != 1 {
		t.Fatalf("expected 1 pet, got %d", count)
	}
}

func TestFutureBirthDateRejected(t *testing.T) {
	mux, database := newTestApp(t)
	catID, _ := seedPetTypes(t, database)
	ownerID := insertOwner(t, database, "George", "Franklin", "110 W. Liberty St.", "Madison", "6085551023")

	rec := doPost(mux, "/owners/"+strconv.FormatInt(ownerID, 10)+"/pets/new", url.Values{
		"name": {"FutureCat"}, "birth_date": {"2099-01-01"}, "type_id": {strconv.FormatInt(catID, 10)},
	})
	if !strings.Contains(rec.Body.String(), "future") {
		t.Fatal("expected future-birth-date error")
	}
}

func TestVisitDateValidation(t *testing.T) {
	mux, database := newTestApp(t)
	catID, _ := seedPetTypes(t, database)
	ownerID := insertOwner(t, database, "George", "Franklin", "110 W. Liberty St.", "Madison", "6085551023")
	petID := insertPet(t, database, "Leo", "2010-09-07", catID, ownerID)

	base := "/owners/" + strconv.FormatInt(ownerID, 10) + "/pets/" + strconv.FormatInt(petID, 10) + "/visits/new"

	bad := doPost(mux, base, url.Values{"visit_date": {today()}, "description": {"Same day"}})
	if !strings.Contains(bad.Body.String(), "after today") {
		t.Fatal("expected same-day rejection")
	}

	good := doPost(mux, base, url.Values{"visit_date": {tomorrow()}, "description": {"Future checkup"}})
	if good.Code != http.StatusFound {
		t.Fatalf("expected 302 for a valid future visit, got %d, body: %s", good.Code, good.Body.String())
	}
}

func TestNonexistentOwnerReturns404(t *testing.T) {
	mux, _ := newTestApp(t)
	rec := doGet(mux, "/owners/99999")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestTrailingSlashDoesNotMatch(t *testing.T) {
	// mirrors Spring 6+'s strict routing default
	mux, _ := newTestApp(t)
	exact := doGet(mux, "/owners")
	trailing := doGet(mux, "/owners/")
	if exact.Code != 200 {
		t.Fatalf("expected /owners -> 200, got %d", exact.Code)
	}
	if trailing.Code != 404 {
		t.Fatalf("expected /owners/ -> 404, got %d", trailing.Code)
	}
}

func TestUnknownPathReturns404(t *testing.T) {
	mux, _ := newTestApp(t)
	rec := doGet(mux, "/this/path/does/not/exist")
	if rec.Code != 404 {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestOwnerDetailsPageShowsInfoDirectly(t *testing.T) {
	mux, database := newTestApp(t)
	ownerID := insertOwner(t, database, "George", "Franklin", "110 W. Liberty St.", "Madison", "6085551023")
	rec := doGet(mux, "/owners/"+strconv.FormatInt(ownerID, 10))
	if !strings.Contains(rec.Body.String(), "George Franklin") || !strings.Contains(rec.Body.String(), "110 W. Liberty St.") {
		t.Fatal("owner details not rendered correctly")
	}
}

func TestEditingOwnerUpdatesInfo(t *testing.T) {
	mux, database := newTestApp(t)
	ownerID := insertOwner(t, database, "George", "Franklin", "110 W. Liberty St.", "Madison", "6085551023")
	rec := doPost(mux, "/owners/"+strconv.FormatInt(ownerID, 10)+"/edit", url.Values{
		"first_name": {"George"}, "last_name": {"Franklin"}, "address": {"999 New St."},
		"city": {"Waunakee"}, "telephone": {"6085559999"},
	})
	if rec.Code != http.StatusFound {
		t.Fatalf("expected 302, got %d", rec.Code)
	}
	details := doGet(mux, "/owners/"+strconv.FormatInt(ownerID, 10))
	if !strings.Contains(details.Body.String(), "999 New St.") || !strings.Contains(details.Body.String(), "Waunakee") {
		t.Fatal("owner edit not reflected")
	}
}

func TestEditingOwnerWithInvalidDataReShowsForm(t *testing.T) {
	mux, database := newTestApp(t)
	ownerID := insertOwner(t, database, "George", "Franklin", "110 W. Liberty St.", "Madison", "6085551023")
	rec := doPost(mux, "/owners/"+strconv.FormatInt(ownerID, 10)+"/edit", url.Values{
		"first_name": {""}, "last_name": {"Franklin"}, "address": {"110 W. Liberty St."},
		"city": {"Madison"}, "telephone": {"not-a-phone"},
	})
	if rec.Code != 200 {
		t.Fatalf("expected 200 (re-rendered), got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "errors") {
		t.Fatal("expected validation errors in response")
	}
	var city string
	database.QueryRow("SELECT city FROM owners WHERE id = ?", ownerID).Scan(&city)
	if city != "Madison" {
		t.Fatal("original data should be untouched")
	}
}

func TestCreatingOwnerWithInvalidDataReShowsForm(t *testing.T) {
	mux, database := newTestApp(t)
	rec := doPost(mux, "/owners/new", url.Values{
		"first_name": {""}, "last_name": {""}, "address": {""}, "city": {""}, "telephone": {"abc"},
	})
	if rec.Code != 200 {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var count int
	database.QueryRow("SELECT COUNT(*) FROM owners").Scan(&count)
	if count != 0 {
		t.Fatal("nothing should have been saved")
	}
}

func TestAddingValidPetSucceeds(t *testing.T) {
	mux, database := newTestApp(t)
	catID, _ := seedPetTypes(t, database)
	ownerID := insertOwner(t, database, "George", "Franklin", "110 W. Liberty St.", "Madison", "6085551023")
	rec := doPost(mux, "/owners/"+strconv.FormatInt(ownerID, 10)+"/pets/new", url.Values{
		"name": {"Leo"}, "birth_date": {"2010-09-07"}, "type_id": {strconv.FormatInt(catID, 10)},
	})
	if rec.Code != http.StatusFound {
		t.Fatalf("expected 302, got %d, body: %s", rec.Code, rec.Body.String())
	}
	details := doGet(mux, "/owners/"+strconv.FormatInt(ownerID, 10))
	if !strings.Contains(details.Body.String(), "Leo") || !strings.Contains(details.Body.String(), "cat") {
		t.Fatal("new pet not visible on owner page")
	}
}

func TestEditingPetUpdatesInfo(t *testing.T) {
	mux, database := newTestApp(t)
	catID, dogID := seedPetTypes(t, database)
	ownerID := insertOwner(t, database, "George", "Franklin", "110 W. Liberty St.", "Madison", "6085551023")
	petID := insertPet(t, database, "Leo", "2010-09-07", catID, ownerID)

	rec := doPost(mux, "/owners/"+strconv.FormatInt(ownerID, 10)+"/pets/"+strconv.FormatInt(petID, 10)+"/edit", url.Values{
		"name": {"Leonardo"}, "birth_date": {"2010-09-07"}, "type_id": {strconv.FormatInt(dogID, 10)},
	})
	if rec.Code != http.StatusFound {
		t.Fatalf("expected 302, got %d, body: %s", rec.Code, rec.Body.String())
	}
	details := doGet(mux, "/owners/"+strconv.FormatInt(ownerID, 10))
	if !strings.Contains(details.Body.String(), "Leonardo") || !strings.Contains(details.Body.String(), "dog") {
		t.Fatal("pet edit not reflected")
	}
}

func TestEditingPetToAnotherPetsNameRejected(t *testing.T) {
	mux, database := newTestApp(t)
	catID, _ := seedPetTypes(t, database)
	ownerID := insertOwner(t, database, "Jean", "Coleman", "105 N. Lake St.", "Monona", "6085552654")
	insertPet(t, database, "Max", "2012-09-04", catID, ownerID)
	samanthaID := insertPet(t, database, "Samantha", "2012-09-04", catID, ownerID)

	rec := doPost(mux, "/owners/"+strconv.FormatInt(ownerID, 10)+"/pets/"+strconv.FormatInt(samanthaID, 10)+"/edit", url.Values{
		"name": {"Max"}, "birth_date": {"2012-09-04"}, "type_id": {strconv.FormatInt(catID, 10)},
	})
	if rec.Code != 200 {
		t.Fatalf("expected 200 (re-rendered), got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "already exists") {
		t.Fatal("expected duplicate-name error")
	}
	var name string
	database.QueryRow("SELECT name FROM pets WHERE id = ?", samanthaID).Scan(&name)
	if name != "Samantha" {
		t.Fatal("pet name should be unchanged")
	}
}

func TestEditingPetToItsOwnNameIsAllowed(t *testing.T) {
	mux, database := newTestApp(t)
	catID, _ := seedPetTypes(t, database)
	ownerID := insertOwner(t, database, "George", "Franklin", "110 W. Liberty St.", "Madison", "6085551023")
	petID := insertPet(t, database, "Leo", "2010-09-07", catID, ownerID)

	rec := doPost(mux, "/owners/"+strconv.FormatInt(ownerID, 10)+"/pets/"+strconv.FormatInt(petID, 10)+"/edit", url.Values{
		"name": {"Leo"}, "birth_date": {"2010-09-07"}, "type_id": {strconv.FormatInt(catID, 10)},
	})
	if rec.Code != http.StatusFound {
		t.Fatalf("expected 302 (not rejected as a false-positive duplicate), got %d, body: %s", rec.Code, rec.Body.String())
	}
}

func TestVisitsListedOldestFirst(t *testing.T) {
	mux, database := newTestApp(t)
	catID, _ := seedPetTypes(t, database)
	ownerID := insertOwner(t, database, "Jean", "Coleman", "105 N. Lake St.", "Monona", "6085552654")
	petID := insertPet(t, database, "Samantha", "2012-09-04", catID, ownerID)
	database.Exec("INSERT INTO visits (visit_date, description, pet_id) VALUES (?, ?, ?)", "2013-01-04", "spayed", petID)
	database.Exec("INSERT INTO visits (visit_date, description, pet_id) VALUES (?, ?, ?)", "2013-01-01", "rabies shot", petID)

	rec := doGet(mux, "/owners/"+strconv.FormatInt(ownerID, 10))
	body := rec.Body.String()
	rabiesIdx := strings.Index(body, "rabies shot")
	spayedIdx := strings.Index(body, "spayed")
	if rabiesIdx == -1 || spayedIdx == -1 {
		t.Fatal("both visits should be present")
	}
	if rabiesIdx > spayedIdx {
		t.Fatal("earlier visit (rabies shot, 01-01) should be listed before the later one (spayed, 01-04)")
	}
}

func TestOwnerModelAddPetGetPet(t *testing.T) {
	// Exercises the Owner aggregate's add and lookup behavior directly.
	database, err := db.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	ownerID := insertOwner(t, database, "Eduardo", "Rodriquez", "2693 Commerce St.", "McFarland", "6085558763")
	owner, err := db.FindOwnerByID(database, ownerID)
	if err != nil || owner == nil {
		t.Fatal("failed to load owner")
	}

	rosy := &models.Pet{NamedEntity: models.NamedEntity{Name: "Rosy"}, BirthDate: "2011-04-17", TypeID: 1}
	owner.AddPet(rosy)

	if got := owner.GetPet("rosy", false); got != rosy {
		t.Fatal("case-insensitive in-memory lookup should find the just-added pet")
	}
	if got := owner.GetPet("Nonexistent", false); got != nil {
		t.Fatal("expected nil for a name that doesn't exist")
	}
}
