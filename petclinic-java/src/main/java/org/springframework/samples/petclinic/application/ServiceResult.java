package org.springframework.samples.petclinic.application;

public record ServiceResult<T>(ResultCategory category, T data, String field) {

	public static <T> ServiceResult<T> success(T data) {
		return new ServiceResult<>(ResultCategory.SUCCESS, data, null);
	}

	public static <T> ServiceResult<T> notFound() {
		return new ServiceResult<>(ResultCategory.NOT_FOUND, null, null);
	}

	public static <T> ServiceResult<T> validationError(String field) {
		return new ServiceResult<>(ResultCategory.VALIDATION_ERROR, null, field);
	}

	public static <T> ServiceResult<T> conflict(String field) {
		return new ServiceResult<>(ResultCategory.CONFLICT, null, field);
	}

}
