package net

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

func CallNet() (ok bool, detail string) {

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", "https://www.example.com", nil)
	if err != nil {
		return false, err.Error()
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return false, err.Error()
	}
	defer res.Body.Close()
	return true, ""
}

func CheckNet() {
	netRes, detail := CallNet()
	if netRes {
		fmt.Println("connected successfully")
	} else {
		fmt.Println("Connection fail:", detail)
	}
}
