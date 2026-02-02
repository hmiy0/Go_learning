package main

import (
	"errors"
	"testing"
)

func TestGetUTFLength(t *testing.T) {
	tests := []struct {
		name        string
		bytes       []byte
		expectValue int
		expectError error
	}{
		{"test 0 === пустая строка", []byte(""), 0, nil},
		{"test 1 === латиница", []byte("hello"), 5, nil},
		{"test 2 === битый UTF-8", []byte{0xFF}, 0, ErrInvalidUTF8}, // ← ВАЖНО: {0xFF}, а не "0xFF"
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotLen, gotError := GetUTFLength(tt.bytes)

			// Проверяем ошибку правильно
			if tt.expectError == nil {
				if gotError != nil {
					t.Errorf("ожидалась ошибка nil, получена: %v", gotError)
				}
			} else {
				if !errors.Is(gotError, tt.expectError) {
					t.Errorf("ожидалась ошибка %v, получена: %v", tt.expectError, gotError)
				}
			}

			// Проверяем значение только если ошибки нет
			if gotError == nil && gotLen != tt.expectValue {
				t.Errorf("длина: got %d, want %d", gotLen, tt.expectValue)
			}
		})
	}
}
