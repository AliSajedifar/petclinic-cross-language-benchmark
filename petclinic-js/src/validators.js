const FIXED_CURRENT_DATE = "2026-09-04";

function fixedClock() {
  return FIXED_CURRENT_DATE;
}

function trimAscii(value) {
  if (typeof value !== "string") return "";
  return value.replace(/^[\x09-\x0d\x20]+|[\x09-\x0d\x20]+$/g, "");
}

function asciiFold(value) {
  return String(value).replace(/[A-Z]/g, (character) => character.toLowerCase());
}

function isPositiveInteger(value) {
  return Number.isInteger(value) && value > 0;
}

function isGregorianDate(value) {
  if (typeof value !== "string" || !/^\d{4}-\d{2}-\d{2}$/.test(value)) return false;
  const [year, month, day] = value.split("-").map(Number);
  const date = new Date(0);
  date.setUTCHours(0, 0, 0, 0);
  date.setUTCFullYear(year, month - 1, day);
  return (
    date.getUTCFullYear() === year &&
    date.getUTCMonth() === month - 1 &&
    date.getUTCDate() === day
  );
}

function currentDateFrom(clock) {
  const value = clock();
  if (typeof value === "string") return value.slice(0, 10);
  return value.toISOString().slice(0, 10);
}

function dateOrdinal(value) {
  const [year, month, day] = value.split("-").map(Number);
  const date = new Date(0);
  date.setUTCHours(0, 0, 0, 0);
  date.setUTCFullYear(year, month - 1, day);
  return date.getTime();
}

function normalizeOwnerInput(input) {
  const source = input || {};
  const value = {
    firstName: trimAscii(source.firstName),
    lastName: trimAscii(source.lastName),
    address: trimAscii(source.address),
    city: trimAscii(source.city),
    telephone: typeof source.telephone === "string" ? source.telephone : "",
  };
  for (const field of ["firstName", "lastName", "address", "city"]) {
    if (!value[field]) return { field, value: null };
  }
  if (!/^[0-9]{10}$/.test(value.telephone)) return { field: "telephone", value: null };
  return { field: null, value };
}

function normalizePetInput(input, clock) {
  const source = input || {};
  const value = {
    name: trimAscii(source.name),
    birthDate: source.birthDate,
    petTypeId: source.petTypeId,
  };
  if (!value.name) return { field: "name", value: null };
  if (
    !isGregorianDate(value.birthDate) ||
    dateOrdinal(value.birthDate) > dateOrdinal(currentDateFrom(clock))
  ) {
    return { field: "birthDate", value: null };
  }
  if (!isPositiveInteger(value.petTypeId)) return { field: "petTypeId", value: null };
  return { field: null, value };
}

function normalizeVisitInput(input, clock) {
  const source = input || {};
  const value = {
    date: source.date,
    description: trimAscii(source.description),
  };
  if (
    !isGregorianDate(value.date) ||
    dateOrdinal(value.date) <= dateOrdinal(currentDateFrom(clock))
  ) {
    return { field: "date", value: null };
  }
  if (!value.description) return { field: "description", value: null };
  return { field: null, value };
}

module.exports = {
  FIXED_CURRENT_DATE,
  asciiFold,
  fixedClock,
  isGregorianDate,
  isPositiveInteger,
  normalizeOwnerInput,
  normalizePetInput,
  normalizeVisitInput,
  trimAscii,
};
