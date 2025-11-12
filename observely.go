package observely

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
)

var (
	once         sync.Once
	stdoutWriter io.Writer
	stderrWriter io.Writer
)

func init() {
	once.Do(startMonitoring)
}

type LogEvent struct {
	Stream string
	Line   string
}

func startMonitoring() {
	// Crear pipes para stdout y stderr
	stdoutReader, stdoutWriter, _ := os.Pipe()
	stderrReader, stderrWriter, _ := os.Pipe()

	originalStdout := os.Stdout
	originalStderr := os.Stderr

	// Redirigimos stdout y stderr al writer del pipe
	os.Stdout = stdoutWriter
	os.Stderr = stderrWriter

	logChan := make(chan *LogEvent, 100)

	// Iniciar goroutines para procesar la salida
	go copyOutput("stdout", stdoutReader, originalStdout, logChan)
	go copyOutput("stderr", stderrReader, originalStderr, logChan)

	// Procesar eventos
	go func() {
		for logLine := range logChan {
			for _, rule := range Rules {
				if strings.Contains(logLine.Line, rule.Match) {
					go sendToServer(logLine.Stream, logLine.Line, rule)
				}
			}
		}
	}()
}

func copyOutput(stream string, reader *os.File, writer io.Writer, logChan chan *LogEvent) {
	defer reader.Close()

	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := scanner.Text()
		// ✅ Imprimir en consola (lo que resuelve tu problema)
		writer.Write([]byte(line + "\n"))
		// evaluar reglas
		logChan <- &LogEvent{Stream: stream, Line: line}
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("Error scanning %s: %v\n", stream, err)
	}
}
