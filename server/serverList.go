package server

import (
	"html/template"
	"log"
	"net/http"
)

var serverList = []string{
	"Server1",
}

func AcessServer(w http.ResponseWriter, r *http.Request) {
	//tmlp := template.New()
	tmlp, err := template.ParseFiles("./view/enterServer.html")
	if err != nil {
		log.Panicln(err)
	}
	if err := tmlp.Execute(w, serverList[0]); err != nil {
		log.Panicln(err)
	}
	//tmlp.Parse()
	//w.Write([]byte(serverList[0]))
}
