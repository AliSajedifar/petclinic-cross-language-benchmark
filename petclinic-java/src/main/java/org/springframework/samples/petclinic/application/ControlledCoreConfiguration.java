package org.springframework.samples.petclinic.application;

import java.time.Clock;
import java.time.Instant;
import java.time.ZoneOffset;

import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;

@Configuration(proxyBeanMethods = false)
class ControlledCoreConfiguration {

	@Bean
	Clock controlledCoreClock() {
		return Clock.fixed(Instant.parse("2026-09-04T12:00:00Z"), ZoneOffset.UTC);
	}

}
