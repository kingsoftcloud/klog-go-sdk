package service

import (
	"fmt"
	"os"
)

type Logger interface {
	Debugf(format string, a ...interface{})
	Infof(format string, a ...interface{})
	Warningf(format string, a ...interface{})
	Errorf(format string, a ...interface{})
}

type EmptyLogger struct{}

func (o *EmptyLogger) Debugf(format string, a ...interface{})   {}
func (o *EmptyLogger) Infof(format string, a ...interface{})    {}
func (o *EmptyLogger) Warningf(format string, a ...interface{}) {}
func (o *EmptyLogger) Errorf(format string, a ...interface{})   {}

type StdOutLogger struct{}

func (o *StdOutLogger) Debugf(format string, a ...interface{}) {
	_, _ = fmt.Fprintf(os.Stdout, format, a...)
}
func (o *StdOutLogger) Infof(format string, a ...interface{}) {
	_, _ = fmt.Fprintf(os.Stdout, format, a...)
}
func (o *StdOutLogger) Warningf(format string, a ...interface{}) {
	_, _ = fmt.Fprintf(os.Stdout, format, a...)
}
func (o *StdOutLogger) Errorf(format string, a ...interface{}) {
	_, _ = fmt.Fprintf(os.Stdout, format, a...)
}
