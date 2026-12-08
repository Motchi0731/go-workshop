package main

import "fmt"

func main(){
	service := "postgresql"

	switch service {
	case "nginx", "apache":
		fmt.Println("web server")
	case "mariadb", "postgresql": 
		fmt.Println("database server")

	}
}
