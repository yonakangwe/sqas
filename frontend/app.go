package main

import (
	"fmt"
	"os"
	"os/signal"
	"sqas/frontend/services/database"
	webserver "sqas/frontend/webserver"
	"sqas/package/log"
	"syscall"

	"sqas/frontend/config"
)

func init() {
	path := config.LoggerPath()
	fmt.Println(path)
	log.SetOptions(
		log.Development(),
		log.WithCaller(true),
		log.WithLogDirs(path),
	)
}
func main() {

	database.Connect()
	defer database.Close()
	go webserver.StartWebserver()

	defer os.Exit(0)

	stop := make(chan os.Signal, 1)
	signal.Notify(
		stop,
		syscall.SIGHUP,
		syscall.SIGINT,
		syscall.SIGQUIT,
	)

	<-stop
	fmt.Println("sqas is shutting down .... 👋 !")
	log.Infoln("sqas is shutting down .... 👋 !")

	go func() {
		<-stop
	}()
}
