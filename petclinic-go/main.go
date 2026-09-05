package main

import (
	"database/sql"
	"embed"
	"log"
	"net/http"
	"os"
	"time"

	"petclinic-go/internal/db"
	"petclinic-go/internal/handlers"
	"petclinic-go/internal/services"
)

//go:embed templates
var templatesFS embed.FS

//go:embed static
var staticFS embed.FS

func buildMux(database *sql.DB) *http.ServeMux {
	mux := http.NewServeMux()

	clock := services.NewFixedClock(time.Date(2026, time.September, 4, 12, 0, 0, 0, time.UTC))
	ownerService := services.NewOwnerService(database, clock)
	petService := services.NewPetService(database, clock)
	visitService := services.NewVisitService(database, clock)
	vetService := services.NewVetService(database, clock)
	ownerH := &handlers.OwnerHandlers{
		DB: database, Owners: ownerService, Pets: petService, Visits: visitService,
	}
	vetH := &handlers.VetHandlers{Vets: vetService}

	mux.Handle("GET /static/", http.FileServerFS(staticFS))

	mux.HandleFunc("GET /{$}", handlers.Welcome)

	mux.HandleFunc("GET /owners/find", ownerH.Find)
	mux.HandleFunc("GET /owners", ownerH.List)
	mux.HandleFunc("GET /owners/new", ownerH.NewForm)
	mux.HandleFunc("POST /owners/new", ownerH.Create)
	mux.HandleFunc("GET /owners/{ownerId}/edit", ownerH.EditForm)
	mux.HandleFunc("POST /owners/{ownerId}/edit", ownerH.Update)
	mux.HandleFunc("GET /owners/{ownerId}", ownerH.Details)
	mux.HandleFunc("GET /owners/{ownerId}/pets/new", ownerH.NewPetForm)
	mux.HandleFunc("POST /owners/{ownerId}/pets/new", ownerH.CreatePet)
	mux.HandleFunc("GET /owners/{ownerId}/pets/{petId}/edit", ownerH.EditPetForm)
	mux.HandleFunc("POST /owners/{ownerId}/pets/{petId}/edit", ownerH.UpdatePet)
	mux.HandleFunc("GET /owners/{ownerId}/pets/{petId}/visits/new", ownerH.NewVisitForm)
	mux.HandleFunc("POST /owners/{ownerId}/pets/{petId}/visits/new", ownerH.CreateVisit)

	mux.HandleFunc("GET /vets.html", vetH.ShowVetList)
	mux.HandleFunc("GET /vets", vetH.ShowResourcesVetList)

	return mux
}

func main() {
	handlers.InitTemplates(templatesFS)

	dbPath := os.Getenv("DATABASE_PATH")
	if dbPath == "" {
		dbPath = "data/petclinic.db"
	}
	database, err := db.Open(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	mux := buildMux(database)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8002"
	}
	log.Printf("PetClinic (Go) listening on http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
