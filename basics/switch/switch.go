package main

import "fmt"

func main() {
    distro := "Debian"

    switch distro {
    case "Debian":
        fmt.Println("Debian Linux detected")
    case "Arch":
        fmt.Println("Arch Linux detected")
    case "Fedora":
        fmt.Println("Fedora Linux detected")
    default:
        fmt.Println("Unknown distribution")
    }
}
