package main

import (
	"fmt"
	"log"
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
	http.HandleFunc("/ws", handler)
	http.ListenAndServe(":8080", nil)
}
func handler(w http.ResponseWriter, r *http.Request) {

	conn, err := status.Upgrade(w, r, nil)
	conn.PingHandler()
	if err != nil {
		log.Fatalln(err)
	}
	defer conn.Close()
	fmt.Println(conn.RemoteAddr())
	//Reads The Message
	mt, message, err := conn.ReadMessage()
	//mt stands for message type
	if err != nil {
		log.Fatalln(err)
	}
	//conn.NextReader()
	fmt.Println(string(message))
	//Writes The Message
	if err := conn.WriteMessage(mt, message); err != nil {
		panic(err)
	}

}
