package main

import (
	"bytes"
	"crypto/sha256"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"log"
	"os"
	"os/user"
	"strconv"

	"golang.org/x/term"

	"snapd-panel/internal/auth"
	"snapd-panel/internal/network"
	"snapd-panel/internal/server"
	"snapd-panel/internal/snapd"
)

func main() {
	if len(os.Args) == 3 && os.Args[1] == "check-network" {
		p, err := network.Parse(os.Args[2])
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(p.Addr())
		return
	}
	if len(os.Args) > 1 {
		if len(os.Args) != 2 {
			log.Fatal("Usage: snapd-panel [passwd|write|check-network ADDRESS/PREFIX]")
		}
		switch os.Args[1] {
		case "passwd":
			if err := passwd(); err != nil {
				log.Fatal(err)
			}
			return
		case "write":
			if os.Geteuid() != 0 {
				log.Fatal("Only the privileged change service can run this command.")
			}
			snapd.RunWrite(os.Stdin, os.Stdout)
			return
		default:
			log.Fatal("Unknown command.")
		}
	}
	if os.Geteuid() == 0 {
		log.Fatal("Run the web service as the dedicated snapd-panel user.")
	}
	host, lan, err := network.Load()
	if err != nil {
		log.Fatal(err)
	}
	log.Fatal(server.Serve(host, lan))
}

func passwd() error {
	if os.Geteuid() != 0 || !term.IsTerminal(0) {
		return errors.New("Run sudo /opt/snapd-panel/snapd-panel passwd in an interactive terminal on the device.")
	}
	group, err := user.LookupGroup("snapd-panel")
	if err != nil {
		return err
	}
	gid, err := strconv.Atoi(group.Gid)
	if err != nil {
		return err
	}
	fmt.Println("Snapd Panel admin password (independent of your Linux account)")
	fmt.Println("Enter 8 to 128 characters. Input is hidden.")
	if _, err := os.Stat(auth.AccountPath); err == nil {
		fmt.Println("Changing the password signs out all browsers.")
	}
	for {
		fmt.Print("New password: ")
		first, err := term.ReadPassword(0)
		fmt.Println()
		if err != nil {
			return err
		}
		if len(first) == 0 {
			return errors.New("Cancelled. Your password has not changed.")
		}
		fmt.Print("Repeat password: ")
		second, err := term.ReadPassword(0)
		fmt.Println()
		if err != nil {
			clear(first)
			return err
		}
		match := bytes.Equal(first, second)
		clear(second)
		if !match {
			clear(first)
			fmt.Println("Passwords do not match. Try again.")
			continue
		}
		err = auth.SetPassword(auth.AccountPath, first, gid)
		clear(first)
		if err != nil {
			if errors.Is(err, auth.ErrLength) {
				fmt.Println(err)
				continue
			}
			return err
		}
		break
	}
	fmt.Println("Password saved.")
	if host, _, err := network.Load(); err == nil {
		fmt.Printf("Sign in as admin at https://%s/\n", host)
	}
	if raw, err := os.ReadFile("/etc/snapd-panel/server.crt"); err == nil {
		if block, _ := pem.Decode(raw); block != nil {
			if cert, e := x509.ParseCertificate(block.Bytes); e == nil {
				digest := sha256.Sum256(cert.Raw)
				fmt.Printf("Certificate SHA-256  % X\n", digest)
			}
		}
	}
	return nil
}
