package service

import (
	"fmt"
	"os"
	"time"
)

type Logger interface {
	Debugf(format string, a ...interface{})
	Infof(format string, a ...interface{})
	Warningf(format string, a ...interface{})
	Errorf(format string, a ...interface{})
}

const (
	LevelDebug   int = 1
	LevelInfo    int = 2
	LevelWarning int = 3
	LevelError   int = 4
)

type kLogger struct {
	level  int
	logger Logger
}

func newKLogger(level int, externalLogger Logger) *kLogger {
	if externalLogger == nil {
		externalLogger = new(stdOutLogger)
	}
	return &kLogger{
		level:  level,
		logger: externalLogger,
	}
}

func (o *kLogger) Debugf(format string, a ...interface{}) {
	if o.level >= LevelDebug {
		o.logger.Debugf(format, a...)
	}
}

func (o *kLogger) Infof(format string, a ...interface{}) {
	if o.level >= LevelInfo {
		o.logger.Infof(format, a...)
	}
}

func (o *kLogger) Warningf(format string, a ...interface{}) {
	if o.level >= LevelWarning {
		o.logger.Warningf(format, a...)
	}
}

func (o *kLogger) Errorf(format string, a ...interface{}) {
	if o.level >= LevelError {
		o.logger.Errorf(format, a...)
	}
}

type stdOutLogger struct{}

var loc, _ = time.LoadLocation("Asia/Shanghai")

func (o *stdOutLogger) print(levelString, format string, a ...interface{}) {
	timeString := time.Now().In(loc).Format("2006-01-02T15:04:05.000+0800")
	extendedFormat := fmt.Sprintf("%s %s %s", timeString, levelString, format)
	_, _ = fmt.Fprintf(os.Stdout, extendedFormat, a...)
}

func (o *stdOutLogger) Debugf(format string, a ...interface{}) {
	o.print("DEBUG", format, a...)
}

func (o *stdOutLogger) Infof(format string, a ...interface{}) {
	o.print("INFO", format, a...)
}

func (o *stdOutLogger) Warningf(format string, a ...interface{}) {
	o.print("WARNING", format, a...)
}
func (o *stdOutLogger) Errorf(format string, a ...interface{}) {
	o.print("ERROR", format, a...)
}
