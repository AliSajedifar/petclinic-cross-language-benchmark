package org.springframework.samples.petclinic.application;

import java.time.LocalDate;

public record PetInput(String name, LocalDate birthDate, Integer petTypeId) {

}
