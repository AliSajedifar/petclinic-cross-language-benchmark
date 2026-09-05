package org.springframework.samples.petclinic.application;

import java.time.LocalDate;

public record VisitInput(LocalDate date, String description) {

}
