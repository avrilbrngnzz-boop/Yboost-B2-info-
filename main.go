package main

import (
	yboost "yboost/src"
	"time"
)

func main() {
	yboost.InitLogger()
	yboost.CreateDB() //a faire
	yboost.StartAutoBackup(2 * time.Minute)
	yboost.StartServer()
}
