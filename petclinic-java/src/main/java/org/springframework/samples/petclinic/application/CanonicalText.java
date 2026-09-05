package org.springframework.samples.petclinic.application;

final class CanonicalText {

	private CanonicalText() {
	}

	static String trimAscii(String value) {
		if (value == null) {
			return null;
		}
		int start = 0;
		int end = value.length();
		while (start < end && isAsciiWhitespace(value.charAt(start))) {
			start++;
		}
		while (end > start && isAsciiWhitespace(value.charAt(end - 1))) {
			end--;
		}
		return value.substring(start, end);
	}

	static boolean hasStoredText(String value) {
		String trimmed = trimAscii(value);
		return trimmed != null && !trimmed.isEmpty();
	}

	static boolean isPhone(String value) {
		if (value == null || value.length() != 10) {
			return false;
		}
		for (int index = 0; index < value.length(); index++) {
			char character = value.charAt(index);
			if (character < '0' || character > '9') {
				return false;
			}
		}
		return true;
	}

	static String foldAscii(String value) {
		StringBuilder folded = new StringBuilder(value.length());
		for (int index = 0; index < value.length(); index++) {
			char character = value.charAt(index);
			folded.append(character >= 'A' && character <= 'Z' ? (char) (character + ('a' - 'A')) : character);
		}
		return folded.toString();
	}

	private static boolean isAsciiWhitespace(char character) {
		return character == ' ' || character >= '\t' && character <= '\r';
	}

}
