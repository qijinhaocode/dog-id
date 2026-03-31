package main

import (
	"dog-id/logger"
	"dog-id/school-service/handlers"
	"dog-id/school-service/models"
)

func main() {
	logger.Info("School Service starting up...")
	student := models.Student{ID: "S001", Name: "Alice", Grade: 10}
	handlers.EnrollStudent(student)

	course := models.Course{ID: "C001", Name: "Math 101", Description: "Introduction to Calculus", Credits: 4}
	handlers.AssignCourse(course)
}
