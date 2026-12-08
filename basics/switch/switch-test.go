 package main

 import "fmt"

 func main(){
	 service := "postgresql"

	 switch service {
	 case "nginx":
		 fmt.Println("nginx service is up")
	 case "apache":
		 fmt.Println("apache service is up")
	 case "mariadb":
		 fmt.Println("mariadb service is up")
     default:
		 fmt.Println("unknown service")
    
	 }
 }
