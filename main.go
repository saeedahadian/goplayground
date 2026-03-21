package main

import (
	"log"
	"os"
	"strconv"
	"strings"
	"syscall"
)

func main() {
	args := os.Args[1:]

	if len(args) != 2 {
		log.Fatalln("Command only accepts 2 arguments: the count and the cmd")
	}

	countStr, cmd := args[0], args[1]
	count, err := strconv.Atoi(countStr)
	if err != nil {
		log.Fatalln(err)
	}

	cmdArr := strings.Split(cmd, " ")

	for range count {
		go syscall.Exec(cmdArr[0], cmdArr[1:], os.Environ())
	}
}
