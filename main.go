package main

import (
	"fmt"
	"net"
	"time"
)

func main() {

	fmt.Println("Opening Restaurant (TCP server)")

	//open restaurant : start listening on port 8080

	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		fmt.Println("can not open restaurant", err)
	}
    defer listener.Close()
	fmt.Println("restaurant open at :8080")
	fmt.Println("Waiting for customers....")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("❌ Customer couldn't enter:", err)
			return
		}

		fmt.Printf("Customer Arrived from %s\n", conn.RemoteAddr())

		go servecustomer(conn)
	}

}

func servecustomer(conn net.Conn) {
	defer conn.Close()

	customerAddr := conn.RemoteAddr().String()
	fmt.Printf("👨‍💼 Waiter assigned to: %s\n", customerAddr)

	// 4. SLOW SERVICE (simulate cooking time)
	conn.Write([]byte("👋 Welcome! Preparing your order...\n"))
	time.Sleep(3 * time.Second) // Kitchen takes time
	conn.Write([]byte("🍕 Here's your pizza! Enjoy!\n"))

	fmt.Printf("✅ Customer %s finished eating\n", customerAddr)
}
