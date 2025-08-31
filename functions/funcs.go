package functions

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Event struct {
	Type    string  `json:"type"`
	Repo    Repo    `json:"repo"`
	Payload Payload `json:"payload"`
}

type Repo struct {
	Name string `json:"name"`
}

type Payload struct {
	Commits []Commit `json:"commits"`
}

type Commit struct {
	Message string `json:"message"`
}

func DecodeResponse(resp *http.Response) {
	var events []Event

	err := json.NewDecoder(resp.Body).Decode(&events)
	CheckError(err)

	PrintEvents(events)
}

func PrintEvents(events []Event) {
	for _, event := range events {
		switch event.Type {
		case "PushEvent":
			fmt.Println("Pushed", len(event.Payload.Commits), "commit on", event.Repo.Name)
		}
	}
}

func CheckError(err error) {
	if err != nil {
		panic(err)
	}
}
