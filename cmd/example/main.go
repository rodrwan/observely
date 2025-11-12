package main

import (
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rodrwan/observely"
	_ "github.com/rodrwan/observely"
	"github.com/sirupsen/logrus"
)

func init() {
	logrus.SetLevel(logrus.DebugLevel)
	logrus.SetFormatter(&logrus.JSONFormatter{})
	logrus.SetOutput(os.Stdout)

	observely.LoadRules([]observely.Rule{
		{ID: "ERR001", Description: "Errores críticos", Match: "ERROR"},
		{ID: "WARN001", Description: "Advertencias", Match: "WARN"},
	})
}

func main() {
	time.Sleep(3 * time.Second)
	logrus.Info("Iniciando aplicación")
	logrus.Error("ERROR: fallo crítico")
	logrus.Warn("WARN: algo pasó")

	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, syscall.SIGTERM, syscall.SIGINT)
	<-signalChan
	logrus.Info("Interrupción recibida, cerrando aplicación")
}
