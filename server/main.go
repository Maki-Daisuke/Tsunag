package main

import (
	"fmt"
	"io"
	"log"
	"net"
)

func main() {
	conn_chan, err := getConn()
	if err != nil {
		log.Fatal(err)
	}

	ln, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Println(err)
			continue
		}
		select {
		case c := <-conn_chan:
			go io.Copy(c, conn)
			go io.Copy(conn, c)
		default:
			fmt.Fprint(conn, "HTTP/1.1 404 Not Found\r\n"+
				"Content-Type: text/plain\r\n"+
				"Content-Length: 35\r\n"+"\r\n"+
				"Client connection is not ready yet.")
		}
	}
}

func getConn() (<-chan net.Conn, error) {
	ln, err := net.Listen("tcp", ":12345")
	if err != nil {
		return nil, err
	}
	conn_chan := make(chan net.Conn, 0)
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				log.Println(err)
				continue
			}
			conn_chan <- conn
		}
	}()
	return conn_chan, nil
}
