package server

import (
	serverextras "WebSock/serverExtras"
	"fmt"
	"log"
	"net/http"
)

/*
Each Conn is a client, NOT the server!
So the server must know the active Conns and
make his reposibilities
*/
var activeUsers []serverextras.Client

func Ok(w http.ResponseWriter, r *http.Request) {
	cli := serverextras.NewUser(w, r)
	log.Println(cli.ConnId.RemoteAddr())
	addNewUser(cli)
	showActives(activeUsers)
	mt, p, err := cli.ConnId.ReadMessage()
	if err != nil {
		log.Fatalln(err)
	}
	for user := range activeUsers {
		activeUsers[user].ConnId.WriteMessage(mt, p)
	}
	/*
		for {
			_, _, err := conn.NextReader()
			if err != nil {
				break
			}
			fmt.Println(string(message))
		}

	*/
}
func showActives([]serverextras.Client) {
	for users := range activeUsers {
		fmt.Println(activeUsers[users])
	}
}
func addNewUser(user serverextras.Client) {
	activeUsers = append(activeUsers, user)
}
