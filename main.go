package main

import (
	"electronic-journal/journal"
	"fmt"
	"log"
)

func main() {
	j := journal.NewJournal()

	err := j.AddStudent(1, "Ivan")
	if err != nil {
		log.Fatal(err)
	}

	err = j.AddStudent(2, "Anna")
	if err != nil {
		log.Fatal(err)
	}

	err = j.AddStudent(3, "Maria")
	if err != nil {
		log.Fatal(err)
	}

	_ = j.SetScore(1, 78)
	_ = j.SetScore(2, 92)
	_ = j.SetScore(3, 85)

	fmt.Println("Все студенты:")
	printStudents(j.StudentsSortedByName())

	score, err := j.GetScore(1)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println()
	fmt.Printf("Балл студента с id=1: %d\n", score)

	average, err := j.AverageScore()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Средний балл: %.2f\n", average)

	maxStudent, err := j.MaxStudent()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Максимальный балл: %s — %d\n", maxStudent.Name, maxStudent.Score)

	minStudent, err := j.MinStudent()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Минимальный балл: %s — %d\n", minStudent.Name, minStudent.Score)

	fmt.Println()
	fmt.Println("Студенты с баллом не ниже 80:")
	printStudents(j.StudentsNotLowerThan(80))

	fmt.Println()
	fmt.Printf("Количество студентов ниже 80: %d\n", j.CountBelow(80))

	err = j.SaveToFile("journal.json")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println()
	fmt.Println("Журнал сохранен в файл journal.json")
}

func printStudents(students []journal.Student) {
	for _, student := range students {
		fmt.Printf("ID: %d, Name: %s, Score: %d\n",
			student.ID,
			student.Name,
			student.Score,
		)
	}
}
