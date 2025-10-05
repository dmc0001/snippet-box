package models

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestInsertSnippet(t *testing.T) {
	// Create a mock DB for testing
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock DB: %v", err)
	}
	defer db.Close()

	// Create SnippetModel with the mock DB
	m := &SnippetModel{DB: db}

	t.Run("successful insert", func(t *testing.T) {
		// Set up expectations
		mock.ExpectExec("INSERT INTO snippets").
			WithArgs("Test Title", "Test Content", 7).
			WillReturnResult(sqlmock.NewResult(123, 1))

		// Call the method being tested
		id, err := m.Insert("Test Title", "Test Content", 7)

		// Check results
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if id != 123 {
			t.Errorf("expected ID 123, got %d", id)
		}
	})

	t.Run("database error", func(t *testing.T) {
		// Set up expectations for error case
		mock.ExpectExec("INSERT INTO snippets").
			WithArgs("Error Title", "Error Content", 7).
			WillReturnError(errors.New("database error"))

		// Call the method being tested
		_, err := m.Insert("Error Title", "Error Content", 7)

		// Check results
		if err == nil {
			t.Errorf("expected error, got nil")
		}
	})

	// Verify all expectations were met
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}
