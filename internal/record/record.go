package record

import (
	"fmt"
	"os"
	"strings"
	"time"
)

const (
	Red = 31 + iota
	Green
	Blue
)

var (
	EnableColor     bool
	EnableTimestamp bool
)

func wrapColor(color int, value ...any) string {
	if !EnableColor {
		return fmt.Sprint(value...)
	}
	return fmt.Sprintf("\033[1;%vm", color) + fmt.Sprint(value...) + "\033[1;0m"
}

func wrapHeader(color int, prefix string) string {
	if !EnableTimestamp {
		return wrapColor(color, prefix)
	}
	return wrapColor(Blue, time.Now().Format(time.DateTime)) + " " + wrapColor(color, prefix)
}

func Build(value ...any) string {
	var builder strings.Builder
	for index, arg := range value {
		if index > 0 {
			builder.WriteByte(' ')
		}
		builder.WriteString(fmt.Sprint(arg))
	}
	return builder.String()
}

func Buildln(value ...any) string {
	return Build(value...) + "\n"
}

func wrapLogln(color int, prefix string, value ...any) string {
	return fmt.Sprintf("[%v]: %v", wrapHeader(color, prefix), Buildln(value...))
}

func Fprint(inout *os.File, value ...any) {
	fmt.Fprint(inout, Build(value...))
}

func Print(value ...any) {
	Fprint(os.Stdout, value...)
}

func Println(value ...any) {
	fmt.Fprint(os.Stdout, Buildln(value...))
}

func Info(value ...any) {
	Fprint(os.Stdout, wrapLogln(Green, "INFO", value...))
}

func Error(value ...any) {
	Fprint(os.Stderr, wrapLogln(Red, "ERROR", value...))
	os.Exit(1)
}
