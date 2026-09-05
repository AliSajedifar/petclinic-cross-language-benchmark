/**
 * Mirrors org.springframework.samples.petclinic.model.
 *
 * Java uses real class inheritance (BaseEntity -> NamedEntity/Person).
 * JS classes can only extend one parent, and our domain classes are plain
 * row-wrapper objects (not an ORM base class), so the same hierarchy is
 * expressed here as mixin functions applied in the same order Java declares
 * `extends`: e.g. `class Owner extends Person` becomes `mixPerson(Owner)`.
 */

/** Mirrors BaseEntity: just an id and an isNew() check. */
function mixBaseEntity(Base) {
  return class extends Base {
    get isNew() {
      // Mirrors BaseEntity.isNew(): true until the row has been saved.
      return this.id === undefined || this.id === null;
    }
  };
}

/** Mirrors NamedEntity extends BaseEntity: adds `name`. */
function mixNamedEntity(Base) {
  return class extends mixBaseEntity(Base) {
    toString() {
      return this.name;
    }
  };
}

/** Mirrors Person extends BaseEntity: adds firstName/lastName. */
function mixPerson(Base) {
  return class extends mixBaseEntity(Base) {
    get fullName() {
      return `${this.firstName} ${this.lastName}`;
    }
  };
}

class Empty {}

module.exports = { Empty, mixBaseEntity, mixNamedEntity, mixPerson };
