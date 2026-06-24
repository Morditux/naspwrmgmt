// nas is a CLI tool to manage a QNAP NAS power state.
//
// Commands:
//
//	sleep  — put the NAS into deep sleep (S3 suspend-to-RAM) via SSH
//	wake   — wake the NAS using Wake-on-LAN (magic packet over UDP broadcast)
package main

import (
	"encoding/hex"
	"flag"
	"fmt"
	"net"
	"os"
	"time"

	"golang.org/x/crypto/ssh"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "usage: nas <sleep|wake> [options]\n")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "sleep":
		sleepCmd(os.Args[2:])
	case "wake":
		wakeCmd(os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\nusage: nas <sleep|wake> [options]\n", os.Args[1])
		os.Exit(1)
	}
}

// sleepCmd handles the "sleep" subcommand: it connects to the QNAP NAS via SSH
// and executes the official QNAP deep-sleep script (/etc/init.d/pw_sleep.sh).
//
// The host key is accepted blindly (InsecureIgnoreHostKey), matching the
// AutoAddPolicy described in the specification. Credentials are passed as
// flags — never stored.
func sleepCmd(args []string) {
	fs := flag.NewFlagSet("sleep", flag.ExitOnError)
	host := fs.String("host", "", "QNAP NAS IP address")
	port := fs.Int("port", 22, "SSH port")
	user := fs.String("user", "", "SSH username")
	pass := fs.String("pass", "", "SSH password")
	fs.Parse(args)

	if *host == "" || *user == "" || *pass == "" {
		fmt.Fprintf(os.Stderr, "usage: nas sleep -host <IP> -user <user> -pass <password> [-port 22]\n")
		os.Exit(1)
	}

	config := &ssh.ClientConfig{
		User: *user,
		Auth: []ssh.AuthMethod{
			ssh.Password(*pass),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         10 * time.Second,
	}

	addr := fmt.Sprintf("%s:%d", *host, *port)
	client, err := ssh.Dial("tcp", addr, config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ssh connection failed: %v\n", err)
		os.Exit(1)
	}
	defer client.Close()

	session, err := client.NewSession()
	if err != nil {
		fmt.Fprintf(os.Stderr, "ssh session failed: %v\n", err)
		os.Exit(1)
	}
	defer session.Close()

	// Start (non-blocking) so the command is sent but we don't
	// wait for it to finish — the NAS will kill the connection
	// during the suspend process.
	err = session.Start("/etc/init.d/pw_sleep.sh &")
	if err != nil {
		fmt.Fprintf(os.Stderr, "sleep command failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("sleep command sent successfully")
}

// wakeCmd handles the "wake" subcommand: it parses the MAC address flag and
// delegates to wakeOnLAN to build and send the magic packet.
func wakeCmd(args []string) {
	fs := flag.NewFlagSet("wake", flag.ExitOnError)
	macStr := fs.String("mac", "", "MAC address of the NAS (e.g. AA:BB:CC:DD:EE:FF)")
	fs.Parse(args)

	if *macStr == "" {
		fmt.Fprintf(os.Stderr, "usage: nas wake -mac <MAC_ADDRESS>\n")
		os.Exit(1)
	}

	wakeOnLAN(*macStr)
}

// wakeOnLAN builds a standard magic packet from the given MAC address and
// sends it via UDP broadcast (255.255.255.255:9). The magic packet consists of
// 6 bytes set to 0xFF followed by the target MAC address repeated 16 times.
//
// After sending, it waits 60 seconds — the typical QNAP boot time — before
// returning.
func wakeOnLAN(mac string) {
	cleaned := cleanMAC(mac)

	macBytes, err := hex.DecodeString(cleaned)
	if err != nil || len(macBytes) != 6 {
		fmt.Fprintf(os.Stderr, "invalid MAC address: %s\n", mac)
		os.Exit(1)
	}

	packet := make([]byte, 6+16*6)
	for i := range 6 {
		packet[i] = 0xFF
	}
	for i := range 16 {
		copy(packet[6+i*6:], macBytes)
	}

	conn, err := net.DialUDP("udp", nil, &net.UDPAddr{
		IP:   net.IPv4(255, 255, 255, 255),
		Port: 9,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "udp dial failed: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close()

	_, err = conn.Write(packet)
	if err != nil {
		fmt.Fprintf(os.Stderr, "magic packet send failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("magic packet sent to %s\n", mac)
	fmt.Println("waiting 60 seconds for NAS to boot...")
	time.Sleep(60 * time.Second)
	fmt.Println("wake sequence complete")
}

// cleanMAC strips colon (:) and dash (-) separators from a MAC address string,
// returning a plain hexadecimal string suitable for hex.DecodeString.
func cleanMAC(mac string) string {
	result := make([]byte, 0, len(mac))
	for _, c := range mac {
		if c == ':' || c == '-' {
			continue
		}
		result = append(result, byte(c))
	}
	return string(result)
}
