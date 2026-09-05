package services

import "petclinic-go/internal/models"

type OwnerPetView struct {
	Owner *models.Owner
	Pet   *models.Pet
}

func LoadOwnerPet(ownerService *OwnerService, ownerID, petID int64) (OwnerPetView, Category, error) {
	ownerResult, err := ownerService.GetOwner(ownerID)
	if err != nil {
		return OwnerPetView{}, "", err
	}
	if ownerResult.Category != Success {
		return OwnerPetView{}, NotFound, nil
	}
	pet := ownerResult.Owner.GetPetByID(petID)
	if pet == nil {
		return OwnerPetView{}, NotFound, nil
	}
	return OwnerPetView{Owner: ownerResult.Owner, Pet: pet}, Success, nil
}
