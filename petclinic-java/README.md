# Run PetClinic in Java

This guide adapts the supplied Spring PetClinic documentation for the benchmark. The Java application uses Spring Boot 4.1.0, Spring MVC, Spring Data JPA/Hibernate and Thymeleaf. The selected database is embedded H2. Start in `petclinic-java/` with PowerShell, a JDK on PATH and `JAVA_HOME` pointing to that JDK. The [POM](pom.xml) targets Java 17. The verified runtime is Temurin 21.0.12.

## Build and start with disposable H2

The [Maven wrapper configuration](.mvn/wrapper/maven-wrapper.properties) selects Maven 3.9.16. The first build resolves the distribution, plugins and dependencies. There is no separate package lock. This command builds the executable JAR and runs the 20 controlled contract cases using H2.

```powershell
.\mvnw.cmd "-Dtest=ControlledCoreContractTests" package
java -jar target/spring-petclinic-4.0.0-SNAPSHOT.jar --server.address=127.0.0.1 --database=h2 --spring.datasource.url=jdbc:h2:mem:petclinic
```

Open the owner search at `http://localhost:8080/owners?lastName=Fran`. The detail page shows George Franklin and Leo. Stop with Ctrl+C. A new process starts with fresh data. To choose another port, append `--server.port=8081` to the Java command.

Spring loads [schema.sql](src/main/resources/db/h2/schema.sql) and [data.sql](src/main/resources/db/h2/data.sql) at startup. The schema drops and recreates benchmark tables. Keep the in-memory URL above for disposable runs. JPA uses `ddl-auto=none`. [Application properties](src/main/resources/application.properties) select the SQL resources. The retained MySQL and PostgreSQL profiles require separate services and have their own connection settings.

## Run the broader suite

```powershell
.\mvnw.cmd test
```

This adds native application tests, shared readiness cases and Java compatibility checks. With Docker unavailable, MySQL tests skip and the PostgreSQL suite stops at its Docker availability check. With a running Docker engine, the latter can recreate a Compose service and renew anonymous volumes. Use a disposable Compose project for that run. The H2 build above needs no Docker daemon.

The Windows wrapper accepts a regular directory or linked Maven user home. On a POSIX shell the corresponding wrapper is `./mvnw`. The verified build uses Maven. The [Gradle build](build.gradle), Compose profiles, CSS regeneration and native-image build are separate paths.

[Project overview](../README.md) · [Developer guide](../docs/DEVELOPMENT.md) · [Java license](LICENSE.txt) · [Provenance](../docs/PROVENANCE.md)
