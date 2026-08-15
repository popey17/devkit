package port

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"time"
)

func CheckPort() {
	args := os.Args
	if len(args) < 3 {
		fmt.Println("please specify the port number")
		return
	}

	_, err := strconv.Atoi(args[2])
	if err != nil {
		fmt.Println("port must be a number")
		return
	}

	url := fmt.Sprintf("localhost:%s", args[2])

	conn, err := net.DialTimeout("tcp", url, 2*time.Second)

	if err != nil {
		var netError net.Error
		if errors.As(err, &netError) && netError.Timeout() {
			fmt.Println("connection time out")
		} else {
			fmt.Printf("port %s is free to use.\n", args[2])
		}
		return
	}

	defer conn.Close()

	fmt.Printf("port %s is in used by some program.\n", args[2])
}
