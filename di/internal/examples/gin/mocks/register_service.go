package mocks

import (
	"io"

	"github.com/sirupsen/logrus"
	"github.com/victormf2/criss/di"
	"github.com/victormf2/criss/di/internal/examples/gin/setup"
)

func RegisterTestServices(c *di.Container) {
	setup.RegisterServices(c)

	di.RegisterScoped[*logrus.Entry](c, func() *logrus.Entry {

		logger := logrus.New()
		logger.Out = io.Discard
		return logrus.NewEntry(logger)
	})
}
