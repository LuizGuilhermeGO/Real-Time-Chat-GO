package serverextras

import (
	"log"
	"net/http"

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

var (
	connClient Client
)

func NewUser(w http.ResponseWriter, r *http.Request) Client {
	conn, err := status.Upgrade(w, r, nil)
	if err != nil {
		log.Fatalln(err)
	}
	connClient.ConnId = conn
	connClient.active = true
	return connClient
}

// func (connClient *Client) activeConn() {
// 	fmt.Println(connClient.connId)
// }

// func (conn *Client) newClent(incomingConn *websocket.Conn) {
// 	conn.connId = incomingConn
// }
