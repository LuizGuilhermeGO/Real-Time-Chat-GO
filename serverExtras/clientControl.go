package serverextras

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

/*
Aqui Vai Ficar A Lógica Dos Clientes Que Vão Acessar
o Server, então criação de novos clis, fechar conexão,
receber mensagens do server e de outros vão ficar aqui
*/
/*
	connectionAdress -> Allow To Read/Send Messages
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
	//Message chan byte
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
	connectedCli = append(connectedCli, connClient)
	return connClient
}

// BroadCast for all users maybe?
func BroadCast() {
	fmt.Println("PlaceHolder")
	//Client.Write()
}
func (c Client) Write() {

	w, err := connClient.ConnId.NextWriter(websocket.TextMessage)
	if err != nil {
		w.Write([]byte("Deu Ruim"))
	}
	w.Write([]byte("Deu Certo ;D"))
	w.Close()
}

// func (connClient *Client) activeConn() {
// 	fmt.Println(connClient.connId)
// }

// func (conn *Client) newClent(incomingConn *websocket.Conn) {
// 	conn.connId = incomingConn
// }
