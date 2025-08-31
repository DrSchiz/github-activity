package main

import (
	"net/http"
	"os"

	funcs "github-activity/functions"
)

func main() {
	userName := os.Args[1]
	getString := "https://api.github.com/users/" + userName + "/events"

	resp, err := http.Get(getString)
	funcs.CheckError(err)

	defer resp.Body.Close()

	funcs.DecodeResponse(resp)

}
