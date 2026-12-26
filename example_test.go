package log_test

import (
	"io"
	"os"

	"charm.land/log/v2"
)

func ExampleLogger_SetOutput() {
	logger := log.New(os.Stdout)
	logger.SetOutput(io.Discard)
	logger.Info("Preheating the oven")
	logger.Print("Checking the temperature")

	logger.SetOutput(os.Stdout)
	logger.Print("Cookies are ready!")
	// Output: Cookies are ready!
}
