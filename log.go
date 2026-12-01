// Copyright (C) 2026  Davi Silva Valério Diniz <davi.diniz101@gmail.com>
//
// This program is free software; you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation; either version 2 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License along
// with this program; if not, see <https://www.gnu.org/licenses/>.
package main

import (
	"fmt"
	"log"
	"os"
	"time"
)

type Level string

const (
	INFO    Level = " INFO  "
	SUCCESS Level = "SUCCESS"
	DEBUG   Level = " DEBUG "
	WARN    Level = " WARN  "
	ERROR   Level = " ERROR "
	PANIC   Level = " PANIC "
)
const (
	colorReset     = "\033[0m"
	colorRed       = "\033[31m"
	colorBrightRed = "\033[91m"
	colorGreen     = "\033[32m"
	colorYellow    = "\033[33m"
	colorBlue      = "\033[34m"
	colorGray      = "\033[90m"
)

var levelColor = map[Level]string{
	INFO:    colorBlue,
	SUCCESS: colorGreen,
	DEBUG:   colorGray,
	WARN:    colorYellow,
	ERROR:   colorRed,
	PANIC:   colorBrightRed,
}

type Logger struct {
	Console    *log.Logger
	File       *log.Logger
	MinLevel   Level
	TimeFormat string
}

func NewLogger(path string, minLevel Level, truncate bool) (*Logger, error) {
	logger := &Logger{
		Console:    log.New(os.Stdout, "", 0),
		MinLevel:   minLevel,
		TimeFormat: "2006-01-02 15:04:05",
	}
	if len(path) > 0 {
		flags := os.O_CREATE
		if truncate {
			flags = flags | os.O_TRUNC
		} else {
			flags = flags | os.O_APPEND
		}
		flags = flags | os.O_WRONLY
		f, err := os.OpenFile(
			path,
			flags,
			0644,
		)
		if err != nil {
			return nil, err
		}
		logger.File = log.New(f, "", 0)
		logger.Info("logging to %v", path)
	}

	return logger, nil
}

func (lg *Logger) log(level Level, format string, args ...any) {
	if level < lg.MinLevel {
		return
	}
	ts := time.Now().Format(lg.TimeFormat)
	color := levelColor[level]
	msg := fmt.Sprintf(format, args...)
	consoleLine := fmt.Sprintf(
		"%s[%s] [% -7s] %s%s",
		color, ts, level, msg, colorReset,
	)
	lg.Console.Println(consoleLine)

	if lg.File != nil {
		fileLine := fmt.Sprintf(
			"[%s] [% -7s] %s",
			ts, level, msg,
		)
		lg.File.Println(fileLine)
	}
}

func (lg *Logger) Info(f string, a ...any)    { lg.log(INFO, f, a...) }
func (lg *Logger) Success(f string, a ...any) { lg.log(SUCCESS, f, a...) }
func (lg *Logger) Debug(f string, a ...any)   { lg.log(DEBUG, f, a...) }
func (lg *Logger) Warn(f string, a ...any)    { lg.log(WARN, f, a...) }
func (lg *Logger) Error(f string, a ...any)   { lg.log(ERROR, f, a...) }

func (lg *Logger) Panic(f string, a ...any) {
	ts := time.Now().Format(lg.TimeFormat)
	color := levelColor[PANIC]

	msg := fmt.Sprintf(f, a...)
	lg.Console.Printf(
		"%s[%s] [% -7s] %s%s\n",
		color, ts, PANIC, msg, colorReset,
	)
	if lg.File != nil {
		lg.File.Printf(
			"[%s] [% -7s] %s\n",
			ts, PANIC, msg,
		)
	}

	panic(msg)
}
