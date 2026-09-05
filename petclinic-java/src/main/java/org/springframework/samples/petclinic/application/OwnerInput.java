package org.springframework.samples.petclinic.application;

public record OwnerInput(String firstName, String lastName, String address, String city, String telephone) {

}
