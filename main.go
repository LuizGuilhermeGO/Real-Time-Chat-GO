package main

import (
	"WebSock/server"
	"net/http"

	"github.com/gorilla/websocket"
)

var status = websocket.Upgrader{
	WriteBufferSize: 1024,
	ReadBufferSize:  1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

/*
	Pelo Oque eu saquei:
	Buffer -> Armazena Temporariamente Valores
	Buffer Nesse Caso => É para I/O, ler os valores dos usuarios e o server escreve de volta
*/
//var activeConns = make(map[string]websocket.Conn)

func main() {
	//Mux não vai
	//var server = http.NewServeMux()
	http.HandleFunc("/ws", server.Ok)
	http.ListenAndServe(":8080", nil)
}
