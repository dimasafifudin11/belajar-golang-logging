package belajar_golang_logger

import (
	"testing"

	"github.com/sirupsen/logrus"
)

func TestField(t *testing.T) {
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{})

	logger.WithField("Username", "Afifudin").Info("Hello Logging")

	logger.WithField("username", "Afifudin").
		WithField("name", "Muhammad Dimas Afifudin").
		Info("Hello Logging")
}

func TestFields(t *testing.T) {
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{})

	logger.WithFields(logrus.Fields{
		"username": "Afifudin",
		"name":     "Muhammad Dimas Afifudin",
	}).Info("Hello World")
}
