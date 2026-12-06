package main

import "fmt"

func main() {
	hostname := "thumper"
	cores 	 := 2
	isLinux  := true
	memory 	 := 7.4

	fmt.Printf("Hostname: %s\n", hostname)
	fmt.Printf("Cpu's' core: %d\n", cores)
	fmt.Printf("OS is Debian: %t\n", isLinux)
	fmt.Printf("Alloted memory on pod is %.1f", memory)

}
