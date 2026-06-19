package main

import (
	"log"
	"net"
)

func main() {
	s := newServer()
	go s.run() //start server to process commands

	listener, err := net.Listen("tcp", ":9090")
	if err != nil {
		log.Fatalf("Error starting server: %s", err)
	}
	defer listener.Close()
	log.Print("started server on :9090")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Error accepting connection: %s", err.Error())
			continue
		}
		go s.newClient(conn)
	}
}
