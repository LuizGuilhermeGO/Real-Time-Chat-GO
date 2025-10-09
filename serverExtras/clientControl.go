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
	ConnectedCli []Client
)

func NewUser(w http.ResponseWriter, r *http.Request) Client {
	conn, err := status.Upgrade(w, r, nil)
	if err != nil {
		log.Fatalln(err)
	}
	connClient.ConnId = conn
	ConnectedCli = append(ConnectedCli, connClient)
	return connClient
}

// BroadCast for all users maybe?
func BroadCast(broadCast []byte) {
	for _, user := range ConnectedCli {
		user.Write(broadCast)
	}
	//Client.Write()
}

/*
closeHandler := conn.CloseHandler()

	conn.SetCloseHandler(func(code int, text string) error {
	    // Add your code here ...
	    err := closeHandler(code, text)
	    // ... or here.
	    return err
	})
*/
func (c Client) Read() (readChan chan []byte, err error) {
	read := make([]byte, 128)
	rChan := make(chan []byte)
	//This Shit Break My Mind More Than Anything, I Love It

	//If the client decides to send a ping to the server

	//Pong -> The Client Decides to send a pong, it response with ping
	// c.ConnId.SetPongHandler(func(appData string) error {
	// 	log.Printf("Ping")
	// 	return nil
	// })
	/*
		Go Routine for read the byte slice,
		whatever the io.Reader reads it goes to
		the channel and goes directly to the Write function below this function
	*/
	_, r, err := c.ConnId.NextReader()
	if err != nil {
		log.Println(err)
		return nil, err
	}
	go func() {
		n, err := r.Read(read)
		if err != nil {
			log.Println(err)
			return
		}
		c.ConnId.SetPingHandler(func(appData string) error {
			log.Printf("Pong")
			log.Println(appData)
			return nil
		})
		rChan <- read[:n]
		//Close the channel maybe means that is not going to be another message for this call
		//Thinking a little more, this maybe be a problem...
		close(rChan)
	}()
	return rChan, nil
}

func (c Client) Write(msg []byte) {
	// It take a bit size peek on others codes to see that mt is build in the gorilla libray :v
	w, err := c.ConnId.NextWriter(websocket.TextMessage)
	if err != nil {
		//ConnectedCli = ConnectedCli[1:]
		//log.Panicln(err)
		//fmt.Println(err)
		fmt.Println(ConnectedCli)
		return
	}
	//Sends a Ping Message to Client
	// if err := c.ConnId.WriteMessage(websocket.PongMessage, []byte("Pong")); err != websocket.ErrCloseSent {
	// 	log.Println(err)
	// 	fmt.Println("hm")
	// }
	w.Write(msg)
	w.Close()
}

/*
Show Every Online User in Conextion
*/
func ConnectedUsers() chan Client {
	userCh := make(chan Client)
	go func() {
		for _, user := range ConnectedCli {
			userCh <- user
		}
	}()
	return userCh
}

// func (connClient *Client) activeConn() {
// 	fmt.Println(connClient.connId)
// }

// func (conn *Client) newClent(incomingConn *websocket.Conn) {
// 	conn.connId = incomingConn
// }
