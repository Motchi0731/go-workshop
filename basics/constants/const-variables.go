package main

import "fmt"

func main() {
    var hostname string = "thumper"
    var cores int = 2

    fmt.Println("Hostname:", hostname)
    fmt.Println("CPU cores:", cores)

    cores = 4
    fmt.Println("Updated CPU cores:", cores)
    
    const distro = "Debian"
    const version = 13

    fmt.Println("Distro:", distro)
    fmt.Println("Version:", version)
}
