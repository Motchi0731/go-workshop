package main

import (
    "fmt"
    "os"
    "strings"
)

func main() {
    data, err := os.ReadFile("/etc/os-release")
    if err != nil {
        fmt.Println("Error:", err)
        return
    }

    for _, line := range strings.Split(string(data), "\n") {
        if strings.HasPrefix(line, "ID=") {
            distro := strings.Trim(strings.TrimPrefix(line, "ID="), "\"")

            switch distro {
            case "debian":
                fmt.Println("Debian Linux detected")
            case "arch":
                fmt.Println("Arch Linux detected")
            case "fedora":
                fmt.Println("Fedora Linux detected")
            default:
                fmt.Println("Unknown distribution:", distro)
            }
        }
    }
}
