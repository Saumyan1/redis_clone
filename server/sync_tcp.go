package server

import (
	"fmt"
	"io"
	"log"
	"strconv"
	"net"
	"github.com/Saumyan/config"
	
)

func readcommand(r net.Conn)(string, error){
	buf := make([]byte,512)
	n,err := r.Read(buf[:])
	if err != nil{
		return "",err
	}
	return string(buf[:n]),nil

}

func respond(cmd string, c net.Conn) error{
	if _,err := c.Write([]byte(cmd)); err != nil{
		return err
	}
	return nil
}
func RunSyncTcpServer(){
	log.Println("Starting a synchronous server on ", config.Host, config.Port)
	var conn_conection int = 0


	ln,err := net.Listen("tcp",config.Host+":"+strconv.Itoa(config.Port))
	if err != nil{

		fmt.Print(err)
	}

	for{

		cn,err := ln.Accept()
		if err != nil{
			panic(err)
		}
		conn_conection++

		for{
			command, err := readcommand(cn)
			if err != nil{
				cn.Close()
				conn_conection--
				log.Println("client diconnected", cn.RemoteAddr(), "concurrent_client", conn_conection)
				if err == io.EOF{
					break
				}
				log.Println("err",err)

			}
			log.Println("command:" ,command)
			if err = respond(command, cn); err != nil{
				log.Print("err write: ",err)

			}

		}
	}
}