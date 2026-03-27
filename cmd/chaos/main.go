package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
)

func main() {
	var (
		service string
		action  string
	)
	flag.StringVar(&service, "service", "redis", "Docker Compose service to target")
	flag.StringVar(&action, "action", "stop", "Action: stop, start, restart, pause, unpause")
	flag.Parse()

	args := []string{"compose", action, service}
	cmd := exec.Command("docker", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	log.Printf("running docker %v\n", args)
	if err := cmd.Run(); err != nil {
		log.Fatalf("chaos action failed: %v", err)
	}
	fmt.Printf("chaos action %s applied to %s\n", action, service)
}
