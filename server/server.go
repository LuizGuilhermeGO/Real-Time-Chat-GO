package server

import (
	serverextras "WebSock/serverExtras"
	"net/http"
)

/*
Each Conn is a client, NOT the server!
So the server must know the active Conns and
make his reposibilities
*/

//var writeBytes = make([]byte, 256)

func Ok(w http.ResponseWriter, r *http.Request) {
	cli := serverextras.NewUser(w, r)
	cli.Write()
}

// cli := serverextras.NewUser(w, r)
// log.Println(cli.ConnId.RemoteAddr())
// addNewUser(cli)
// showActives(activeUsers)
// for {
// 	mt, r, err := cli.ConnId.NextReader()
// 	if err != nil {
// 		break
// 	}

// 	n, err := r.Read(writeBytes)
// 	if err != nil {
// 		break
// 	}
// 	// w, err := cli.ConnId.NextWriter(mt)
// 	// if err != nil {
// 	// 	break
// 	// }
// 	for user := range activeUsers {
// 		w, err := activeUsers[user].ConnId.NextWriter(mt)
// 		if err != nil {
// 			break
// 		}
// 		if _, err := w.Write(writeBytes[:n]); err != nil {
// 			break
// 		}
// 		fmt.Println(string(writeBytes[:n]))
// 		w.Close()
//io.Copy(w, r)
//}
// for user := range activeUsers {
// 	err := activeUsers[user].ConnId.WriteMessage(mt, p)
// 	if err != nil {
// 		break
// 	}
// }
//}
//defer cli.ConnId.Close()
//io.Copy()
/*
	for {
		_, _, err := conn.NextReader()
		if err != nil {
			break
		}
		fmt.Println(string(message))
	}

*/

// func showActives([]serverextras.Client) {
// 	for users := range activeUsers {
// 		fmt.Println(activeUsers[users])
// 	}
// }
// func addNewUser(user serverextras.Client) {
// 	activeUsers = append(activeUsers, user)
// }
