package handlers

import (
	"dog-id/logger"
	"dog-id/school-service/models"
)

func AssignCourse(course models.Course) {
	logger.Info("Assigning new course: " + course.Name + " (" + course.Description + ")")
}
