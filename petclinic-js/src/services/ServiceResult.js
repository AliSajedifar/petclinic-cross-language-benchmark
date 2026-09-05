const SUCCESS = "SUCCESS";
const NOT_FOUND = "NOT_FOUND";
const VALIDATION_ERROR = "VALIDATION_ERROR";
const CONFLICT = "CONFLICT";

class ServiceResult {
  constructor(category, data, field) {
    this.category = category;
    this.data = data === undefined ? null : data;
    if (field) this.field = field;
  }

  static success(data) {
    return new ServiceResult(SUCCESS, data);
  }

  static notFound() {
    return new ServiceResult(NOT_FOUND, null);
  }

  static validation(field) {
    return new ServiceResult(VALIDATION_ERROR, null, field);
  }

  static conflict(field) {
    return new ServiceResult(CONFLICT, null, field);
  }
}

module.exports = {
  CONFLICT,
  NOT_FOUND,
  SUCCESS,
  VALIDATION_ERROR,
  ServiceResult,
};
