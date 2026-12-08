package main

import "fmt"

func main() {
    servers := map[string]string{
        "web-01":   "192.168.1.10",
        "db-01":    "192.168.1.20",
        "cache-01": "192.168.1.30",
    	"zfs-01":	"192.168.1.40",
	}

    for name, ip := range servers {
        fmt.Printf("Server: %s | IP: %s\n", name, ip)
    }
}

