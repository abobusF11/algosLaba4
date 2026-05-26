package journal

import (
	"errors"
	"os"
	"testing"
)

func TestAddStudent(t *testing.T) {
	tests := []struct {
		name        string
		id          int
		studentName string
		wantErr     error
	}{
		{
			name:        "add new student",
			id:          1,
			studentName: "Ivan",
			wantErr:     nil,
		},
		{
			name:        "duplicate id",
			id:          1,
			studentName: "Anna",
			wantErr:     ErrStudentAlreadyExist,
		},
	}

	j := NewJournal()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := j.AddStudent(tt.id, tt.studentName)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestSetAndGetScore(t *testing.T) {
	tests := []struct {
		name      string
		id        int
		score     int
		wantScore int
		wantErr   error
	}{
		{
			name:      "set score for existing student",
			id:        1,
			score:     90,
			wantScore: 90,
			wantErr:   nil,
		},
		{
			name:      "student not found",
			id:        2,
			score:     80,
			wantScore: 0,
			wantErr:   ErrStudentNotFound,
		},
	}

	j := NewJournal()
	_ = j.AddStudent(1, "Ivan")

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := j.SetScore(tt.id, tt.score)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}

			if tt.wantErr != nil {
				return
			}

			gotScore, err := j.GetScore(tt.id)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if gotScore != tt.wantScore {
				t.Fatalf("expected score %d, got %d", tt.wantScore, gotScore)
			}
		})
	}
}

func TestGetStudent(t *testing.T) {
	j := NewJournal()

	_ = j.AddStudent(1, "Ivan")
	_ = j.SetScore(1, 78)

	student, err := j.GetStudent(1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if student.ID != 1 {
		t.Fatalf("expected id 1, got %d", student.ID)
	}

	if student.Name != "Ivan" {
		t.Fatalf("expected name Ivan, got %s", student.Name)
	}

	if student.Score != 78 {
		t.Fatalf("expected score 78, got %d", student.Score)
	}
}

func TestAverageScore(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(*Journal)
		want    float64
		wantErr error
	}{
		{
			name: "average score",
			setup: func(j *Journal) {
				_ = j.AddStudent(1, "Ivan")
				_ = j.AddStudent(2, "Anna")
				_ = j.SetScore(1, 80)
				_ = j.SetScore(2, 100)
			},
			want:    90,
			wantErr: nil,
		},
		{
			name:    "no students",
			setup:   func(j *Journal) {},
			want:    0,
			wantErr: ErrNoStudents,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			j := NewJournal()
			tt.setup(j)

			got, err := j.AverageScore()

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}

			if got != tt.want {
				t.Fatalf("expected average %.2f, got %.2f", tt.want, got)
			}
		})
	}
}

func TestMaxStudent(t *testing.T) {
	j := NewJournal()

	_ = j.AddStudent(1, "Ivan")
	_ = j.AddStudent(2, "Anna")
	_ = j.AddStudent(3, "Maria")

	_ = j.SetScore(1, 78)
	_ = j.SetScore(2, 92)
	_ = j.SetScore(3, 85)

	student, err := j.MaxStudent()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if student.ID != 2 {
		t.Fatalf("expected id 2, got %d", student.ID)
	}

	if student.Score != 92 {
		t.Fatalf("expected score 92, got %d", student.Score)
	}
}

func TestMinStudent(t *testing.T) {
	j := NewJournal()

	_ = j.AddStudent(1, "Ivan")
	_ = j.AddStudent(2, "Anna")
	_ = j.AddStudent(3, "Maria")

	_ = j.SetScore(1, 78)
	_ = j.SetScore(2, 92)
	_ = j.SetScore(3, 85)

	student, err := j.MinStudent()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if student.ID != 1 {
		t.Fatalf("expected id 1, got %d", student.ID)
	}

	if student.Score != 78 {
		t.Fatalf("expected score 78, got %d", student.Score)
	}
}

func TestStudentsNotLowerThan(t *testing.T) {
	j := NewJournal()

	_ = j.AddStudent(1, "Ivan")
	_ = j.AddStudent(2, "Anna")
	_ = j.AddStudent(3, "Maria")

	_ = j.SetScore(1, 78)
	_ = j.SetScore(2, 92)
	_ = j.SetScore(3, 85)

	students := j.StudentsNotLowerThan(80)

	if len(students) != 2 {
		t.Fatalf("expected 2 students, got %d", len(students))
	}
}

func TestCountBelow(t *testing.T) {
	j := NewJournal()

	_ = j.AddStudent(1, "Ivan")
	_ = j.AddStudent(2, "Anna")
	_ = j.AddStudent(3, "Maria")

	_ = j.SetScore(1, 78)
	_ = j.SetScore(2, 92)
	_ = j.SetScore(3, 85)

	got := j.CountBelow(80)
	want := 1

	if got != want {
		t.Fatalf("expected %d, got %d", want, got)
	}
}

func TestRemoveStudent(t *testing.T) {
	j := NewJournal()

	_ = j.AddStudent(1, "Ivan")

	err := j.RemoveStudent(1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if j.HasStudent(1) {
		t.Fatal("student should be removed")
	}
}

func TestSaveAndLoadFromFile(t *testing.T) {
	filename := "test_journal.json"

	defer func() {
		_ = os.Remove(filename)
	}()

	j := NewJournal()

	_ = j.AddStudent(1, "Ivan")
	_ = j.AddStudent(2, "Anna")
	_ = j.SetScore(1, 78)
	_ = j.SetScore(2, 92)

	err := j.SaveToFile(filename)
	if err != nil {
		t.Fatalf("unexpected save error: %v", err)
	}

	loadedJournal, err := LoadFromFile(filename)
	if err != nil {
		t.Fatalf("unexpected load error: %v", err)
	}

	score, err := loadedJournal.GetScore(1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if score != 78 {
		t.Fatalf("expected score 78, got %d", score)
	}
}
