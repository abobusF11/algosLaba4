package journal

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
)

var (
	ErrStudentNotFound     = errors.New("student not found")
	ErrStudentAlreadyExist = errors.New("student already exists")
	ErrNoStudents          = errors.New("no students in journal")
)

type Student struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Score int    `json:"score"`
}

type Journal struct {
	students map[int]Student
}

func NewJournal() *Journal {
	return &Journal{
		students: make(map[int]Student),
	}
}

func (j *Journal) AddStudent(id int, name string) error {
	if _, ok := j.students[id]; ok {
		return ErrStudentAlreadyExist
	}

	j.students[id] = Student{
		ID:    id,
		Name:  name,
		Score: 0,
	}

	return nil
}

func (j *Journal) SetScore(id int, score int) error {
	student, ok := j.students[id]
	if !ok {
		return ErrStudentNotFound
	}

	student.Score = score
	j.students[id] = student

	return nil
}

func (j *Journal) GetScore(id int) (int, error) {
	student, ok := j.students[id]
	if !ok {
		return 0, ErrStudentNotFound
	}

	return student.Score, nil
}

func (j *Journal) GetStudent(id int) (Student, error) {
	student, ok := j.students[id]
	if !ok {
		return Student{}, ErrStudentNotFound
	}

	return student, nil
}

func (j *Journal) HasStudent(id int) bool {
	_, ok := j.students[id]
	return ok
}

func (j *Journal) RemoveStudent(id int) error {
	if _, ok := j.students[id]; !ok {
		return ErrStudentNotFound
	}

	delete(j.students, id)
	return nil
}

func (j *Journal) AllStudents() []Student {
	result := make([]Student, 0, len(j.students))

	for _, student := range j.students {
		result = append(result, student)
	}

	return result
}

func (j *Journal) StudentsSortedByName() []Student {
	result := j.AllStudents()

	sort.Slice(result, func(i, k int) bool {
		return result[i].Name < result[k].Name
	})

	return result
}

func (j *Journal) AverageScore() (float64, error) {
	if len(j.students) == 0 {
		return 0, ErrNoStudents
	}

	sum := 0

	for _, student := range j.students {
		sum += student.Score
	}

	return float64(sum) / float64(len(j.students)), nil
}

func (j *Journal) MaxStudent() (Student, error) {
	if len(j.students) == 0 {
		return Student{}, ErrNoStudents
	}

	var best Student
	first := true

	for _, student := range j.students {
		if first || student.Score > best.Score {
			best = student
			first = false
		}
	}

	return best, nil
}

func (j *Journal) MinStudent() (Student, error) {
	if len(j.students) == 0 {
		return Student{}, ErrNoStudents
	}

	var worst Student
	first := true

	for _, student := range j.students {
		if first || student.Score < worst.Score {
			worst = student
			first = false
		}
	}

	return worst, nil
}

func (j *Journal) StudentsNotLowerThan(score int) []Student {
	result := make([]Student, 0)

	for _, student := range j.students {
		if student.Score >= score {
			result = append(result, student)
		}
	}

	sort.Slice(result, func(i, k int) bool {
		return result[i].Name < result[k].Name
	})

	return result
}

func (j *Journal) CountBelow(score int) int {
	count := 0

	for _, student := range j.students {
		if student.Score < score {
			count++
		}
	}

	return count
}

func (j *Journal) SaveToFile(filename string) error {
	students := j.StudentsSortedByName()

	data, err := json.MarshalIndent(students, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal journal: %w", err)
	}

	err = os.WriteFile(filename, data, 0644)
	if err != nil {
		return fmt.Errorf("write file: %w", err)
	}

	return nil
}

func LoadFromFile(filename string) (*Journal, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}

	var students []Student

	err = json.Unmarshal(data, &students)
	if err != nil {
		return nil, fmt.Errorf("unmarshal journal: %w", err)
	}

	j := NewJournal()

	for _, student := range students {
		j.students[student.ID] = student
	}

	return j, nil
}
