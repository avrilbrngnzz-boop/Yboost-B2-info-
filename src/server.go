package yboost

import (
	"log"
	"net"
	"net/http"
	"os"
	"strings"
)

const defaultServerAddr = ":8080"

type UserInfos struct {
	Username              string
	Email                 string
	EmailOrUsername       string
	Password              string
	ConfirmPassword       string
	EditedUsername        string
	EditedEmail           string
	EditedPassword        string
	ConfirmEditedPassword string
	DeleteAccountPassword string
	ProfilePictureURL     string
	PrintError            string
	FlashMessage          string
	FlashType             string
	UserID                int64
	IsConnected           bool
}

func StartServer() {
	http.Handle("/", withRequestUser(initHandler))
	http.Handle("/home", withRequestUser(recipeHomeHandler))
	http.Handle("/createrecipe", withRequestUser(createRecipeHandler))
	http.Handle("/connexion", withRequestUser(connexionHandler))
	http.Handle("/checklogin", withRequestUser(checkloginHandler))
	http.Handle("/checkregister", withRequestUser(checkregisterHandler))
	http.Handle("/editaccount", withRequestUser(editaccountHandler))
	http.Handle("/editusername", withRequestUser(editusernameHandler))
	http.Handle("/editemail", withRequestUser(editemailHandler))
	http.Handle("/editpassword", withRequestUser(editpasswordHandler))
	http.Handle("/deleteaccount", withRequestUser(deleteaccountHandler))
	http.Handle("/logout", withRequestUser(logoutHandler))
	http.Handle("/addPP", withRequestUser(addProfilePictureHandler))
	http.Handle("/deletePP", withRequestUser(deleteProfilePictureHandler))

	http.HandleFunc("/api/recettes", Recettes)

	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	serverAddr := strings.TrimSpace(os.Getenv("SERVER_ADDR"))
	if serverAddr == "" {
		serverAddr = defaultServerAddr
	}

	log.Printf("Server listening on %s", serverURL(serverAddr))
	err := http.ListenAndServe(serverAddr, nil)
	if err != nil {
		log.Fatal(err)
	}
}

func serverURL(serverAddr string) string {
	host, port, err := net.SplitHostPort(serverAddr)
	if err != nil {
		return "http://" + serverAddr
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "localhost"
	}
	return "http://" + net.JoinHostPort(host, port)
}

func withRequestUser(handler func(http.ResponseWriter, *http.Request, *UserInfos)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userInfos := GetUserFromSession(w, r)
		handler(w, r, userInfos)
	}
}
