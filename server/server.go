package server

import (
	serverextras "WebSock/serverExtras"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

/*
Each Conn is a client, NOT the server!
So the server must know the active Conns and
make his reposibilities
*/

//var writeBytes = make([]byte, 256)

func Ok(w http.ResponseWriter, r *http.Request) {
	cli := serverextras.NewUser(w, r)
	for {
		wriBytes, err := cli.Read()
		if err != nil {
			log.Println("AQUI!!!")
			break
		}
		cli.ConnId.WriteControl(websocket.PingMessage, []byte{}, time.Now().Add(time.Minute))
		//serverextras.ConnectedUsers()
		for msg := range wriBytes {
			//  fmt.Println(string(msg))
			serverextras.BroadCast(msg)
		}
		fmt.Println(serverextras.ConnectedCli)
		// go func() {
		// 	cli.Write([]byte("Hi"))
		// }()
	}
	defer func() {
		cli.ConnId.Close()
		serverextras.ConnectedCli = serverextras.ConnectedCli[:1]
	}()
	//cli.Write()
}
