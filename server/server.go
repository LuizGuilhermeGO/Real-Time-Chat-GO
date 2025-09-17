package server

import (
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

func handlerConn(w http.ResponseWriter, r *http.Request) {
	conn, err := status.Upgrade(w, r, nil)
	if err != nil {
		return
	}

}
