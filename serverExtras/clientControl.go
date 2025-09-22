package serverextras

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

/*
Aqui Vai Ficar A Lógica Dos Clientes Que Vão Acessar
o Server, então criação de novos clis, fechar conexão,
receber mensagens do server e de outros vão ficar aqui
*/
var status = websocket.Upgrader{
	WriteBufferSize: 1024,
	ReadBufferSize:  1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type Client struct {
	ConnId *websocket.Conn
	active bool
}

type Message struct {
	MessageType int //I suppose its the length
	Data        []byte
}

var (
	connClient   Client
	connectedCli []Client
)

func NewUser(w http.ResponseWriter, r *http.Request) Client {
	conn, err := status.Upgrade(w, r, nil)

	if err != nil {
		log.Fatalln(err)
	}
	connClient.ConnId = conn
	connClient.active = true
	connectedCli = append(connectedCli, connClient)
	return connClient
}
func SendUsers(connectedClient Client, msg Message) {
	tempoFim := time.Now().Add(5 * time.Second)
	fmt.Println(len(msg.Data))
	//If the Data is not send in 5 seconds, so he will cut the connection
	connectedClient.ConnId.WriteControl(msg.MessageType, msg.Data, tempoFim)
}

func UsersOnline() <-chan Client {
	chanCli := make(chan Client)
	go func() {
		for i := range connectedCli {
			chanCli <- connectedCli[i]
		}
	}()
	return chanCli
}

// func (connClient *Client) activeConn() {
// 	fmt.Println(connClient.connId)
// }

// func (conn *Client) newClent(incomingConn *websocket.Conn) {
// 	conn.connId = incomingConn
// }
