package main

import "fmt"

func main() {
    distros := []string{"Debian", "Arch", "Fedora"}

    fmt.Println(distros)
    fmt.Println("First:", distros[0])
    fmt.Println("Length:", len(distros))
}
