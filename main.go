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
	for {
		fmt.Println("Enter your name:")
		fmt.Scan(&username)

		for {
			fmt.Printf("Your name: %v\n", username)
			if len(username) >= 2 {
				break
			}
			fmt.Println("Name must be at least 2 characters long. Please try again.")
		}

		fmt.Print("Enter number of tickets to book: ")
		var ticketsToBook int
		if ticketsToBook > ticketcount {
			fmt.Printf("Only %v tickets are remaining. Please enter a valid number.\n", ticketcount)
			continue
		}

		fmt.Scan(&ticketsToBook)
		fmt.Println("Booking a ticket...")
		ticketcount = ticketcount - ticketsToBook
		fmt.Printf("Tickets remaining: %v\n", ticketcount)

		fmt.Printf("Welcome %v to the %v booking application!\n", username, concertName)
		var booking []string
		booking = append(booking, username)

		booking[0] = username

		fmt.Printf("Booking confirmed for %v. Enjoy the concert!\n", booking[0])

		for _, name := range booking {
			fmt.Printf("Booking %v\n", name)
		}

	}
}
