# Third-party notices

Project-controlled original material is licensed under [Apache-2.0](LICENSE).
The following redistributed components retain their original terms and notices.
This file provides attribution; it is not an upstream NOTICE or an endorsement.

## Spring PetClinic and build wrappers

Spring PetClinic-derived material retains the existing
[Apache 2.0 license](petclinic-java/LICENSE.txt), copyrights, and author notices.
The supplied Spring/PetClinic images and SCSS are retained as received under that
baseline; no third-party ownership or trademark grant is asserted by this project.
Spring names and logos identify origin and do not imply sponsorship or endorsement.
Exact Java upstream commit/tag ancestry remains unknown.

Maven wrapper scripts retain their Apache Software Foundation attribution.
The matching cached Maven Wrapper 3.3.4 only-script distribution supplies no NOTICE;
no unrelated plugin NOTICE has been substituted. The scripts carry a notice for
their license-URL change to HTTPS. Gradle scripts retain their Apache/SPDX headers,
and `petclinic-java/gradle/wrapper/gradle-wrapper.jar` retains `META-INF/LICENSE`.

## Bootstrap 5.3.8 CSS

[petclinic.css](petclinic-java/src/main/resources/static/resources/css/petclinic.css)
contains Bootstrap 5.3.8 and its existing copyright/MIT header.
Copyright (c) 2011-2025 The Bootstrap Authors.
The complete [MIT license](licenses/Bootstrap-MIT.txt) is copied from the
[Bootstrap 5.3.8 license](https://raw.githubusercontent.com/twbs/bootstrap/v5.3.8/LICENSE).
The surrounding Spring PetClinic CSS keeps its existing Apache notice.

## Bundled fonts

All eight existing font files are retained byte-for-byte, without conversion or renaming.
The copyright, reserved-name, family, and OFL statements were read from their
TTF and WOFF name tables; same-stem EOT/SVG variants are used by the CSS bundle.

| Font bundle | Existing variants | Applicable license |
|---|---|---|
| Montserrat 2.001 | `montserrat-webfont.ttf`, `.woff`, `.eot`, `.svg` | [SIL OFL 1.1 and original copyright](licenses/Montserrat-OFL.txt) |
| Varela Round 1.000 | `varela_round-webfont.ttf`, `.woff`, `.eot`, `.svg` | [SIL OFL 1.1 and original copyright](licenses/Varela-Round-OFL.txt) |

These files reside in `petclinic-java/src/main/resources/static/resources/fonts/`.
Their verified embedded copyright and Reserved Font Name notices are reproduced
in the linked license files; no new owner, assignment, or year is supplied.
The OFL body comes from the [official SIL text](https://openfontlicense.org/documents/OFL.txt).
The fonts are not relicensed under Apache-2.0.

## External dependencies

Libraries resolved through Maven, Gradle, pip, npm, or Go keep their own licenses.
Lockfile dependency-license fields describe those dependencies, not the license
of project-controlled original material. This focused review covers redistributed
files and is not an audit of transitive packages or a claim of endorsement.
