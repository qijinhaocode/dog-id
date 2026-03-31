package handlers

import (
	"dog-id/logger"
	"dog-id/school-service/models"
)

func EnrollStudent(student models.Student) {
	logger.Info("Enrolling new student: " + student.Name)
}
