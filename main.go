package main

import (
	"flag"
	"log"

	"github.com/Saumyan/config"
	"github.com/Saumyan/server"
)




func main(){
	setupFlags()
	log.Print("Rolling the dice")
	server.RunSyncTcpServer()
	

}

func setupFlags(){
	flag.StringVar(&config.Host, "host", "0.0.0.0", "host for the dice server")
	flag.IntVar(&config.Port,"port",7379, "port for the dice server")
	flag.Parse()
}