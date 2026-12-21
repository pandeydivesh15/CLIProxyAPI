// Package util provides helper functions for SSH tunnel instructions.
package util

import "fmt"

// GetIPAddress returns a placeholder host without making outbound IP probes.
func GetIPAddress() string {
	return "<server-ip>"
}

// PrintSSHTunnelInstructions prints SSH tunnel instructions
// for the user to connect to the local OAuth callback server from a remote machine.
func PrintSSHTunnelInstructions(port int) {
	ipAddress := GetIPAddress()
	border := "================================================================================"
	fmt.Println("To authenticate from a remote machine, an SSH tunnel may be required.")
	fmt.Println(border)
	fmt.Println("  Run one of the following commands on your local machine (NOT the server):")
	fmt.Println()
	fmt.Printf("  # Standard SSH command (assumes SSH port 22):\n")
	fmt.Printf("  ssh -L %d:127.0.0.1:%d <user>@%s -p 22\n", port, port, ipAddress)
	fmt.Println()
	fmt.Printf("  # If using an SSH key (assumes SSH port 22):\n")
	fmt.Printf("  ssh -i <path_to_your_key> -L %d:127.0.0.1:%d <user>@%s -p 22\n", port, port, ipAddress)
	fmt.Println()
	fmt.Println("  NOTE: Replace <user> and <server-ip> (and '-p 22' if needed) with your server details.")
	fmt.Println(border)
}
