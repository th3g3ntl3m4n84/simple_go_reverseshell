# simple_go_reverseshell
SImple reverse shell in Golang that fairly bypass Windows Defender.

# Compile the shell
```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o go_shell.exe go_shell.go
```
