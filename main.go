package main

import "fmt"

func main() {

	var concertName string = "MTV Music Fest"
	const ticketPrice float64 = 99.99
	var ticketcount = 2000
	fmt.Println("Hello, " + concertName + " Application!")
	fmt.Printf("Ticket Price is: %v\n", ticketPrice)
	fmt.Println("Total Tickets Available:", ticketcount)
	var username string
	fmt.Println("Enter your name:")
	fmt.Scan(&username)
	fmt.Printf("Your name: %v\n", username)
	fmt.Print("Enter number of tickets to book: ")
	var ticketsToBook int
	fmt.Scan(&ticketsToBook)
	fmt.Println("Booking a ticket...")
	ticketcount = ticketcount - ticketsToBook
	fmt.Printf("Tickets remaining: %v\n", ticketcount)

	fmt.Printf("Welcome %v to the %v booking application!\n", username, concertName)

}
