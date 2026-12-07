package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
)

const (
	conferenceName = "Bison Up Conference"
	totalTickets   = 50
)

var sessions = [3]string{
	"Intro to Go Programming",
	"Building Cloud Services",
	"Concurrency in Practice",
}

var emailPattern = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

type Booking struct {
	FirstName string
	LastName  string
	Email     string
	Tickets   int
}

func readLine(reader *bufio.Reader, prompt string) (string, error) {
	fmt.Print(prompt)
	line, err := reader.ReadString('\n')
	if err != nil && strings.TrimSpace(line) == "" {
		fmt.Println()
		return "", io.EOF
	}
	return strings.TrimSpace(line), nil
}

func isValidName(name string) bool {
	return name != ""
}

func isValidEmail(email string) bool {
	return emailPattern.MatchString(email)
}

func validateTickets(input string, remaining int) (int, error) {
	count, err := strconv.Atoi(input)
	if err != nil {
		return 0, fmt.Errorf("%q is not a whole number", input)
	}
	if count <= 0 {
		return 0, fmt.Errorf("ticket quantity must be at least 1")
	}
	if count > remaining {
		return 0, fmt.Errorf("only %d tickets remaining", remaining)
	}
	return count, nil
}

func readName(reader *bufio.Reader, prompt string) (string, error) {
	for {
		name, err := readLine(reader, prompt)
		if err != nil {
			return "", err
		}
		if isValidName(name) {
			return name, nil
		}
		fmt.Println("Name cannot be blank. Please try again.")
	}
}

func readEmail(reader *bufio.Reader) (string, error) {
	for {
		email, err := readLine(reader, "Enter your email: ")
		if err != nil {
			return "", err
		}
		if isValidEmail(email) {
			return email, nil
		}
		fmt.Println("Invalid email address. Please try again.")
	}
}

func readTickets(reader *bufio.Reader, remaining int) (int, error) {
	for {
		input, err := readLine(reader, "Enter number of tickets: ")
		if err != nil {
			return 0, err
		}
		count, validationErr := validateTickets(input, remaining)
		if validationErr == nil {
			return count, nil
		}
		fmt.Printf("Invalid quantity: %v. Please try again.\n", validationErr)
	}
}

func readBooking(reader *bufio.Reader, remaining int) (Booking, error) {
	var booking Booking
	var err error

	if booking.FirstName, err = readName(reader, "Enter your first name: "); err != nil {
		return Booking{}, err
	}
	if booking.LastName, err = readName(reader, "Enter your last name: "); err != nil {
		return Booking{}, err
	}
	if booking.Email, err = readEmail(reader); err != nil {
		return Booking{}, err
	}
	if booking.Tickets, err = readTickets(reader, remaining); err != nil {
		return Booking{}, err
	}
	return booking, nil
}

func askAnother(reader *bufio.Reader) (bool, error) {
	for {
		answer, err := readLine(reader, "Book another reservation? (y/n): ")
		if err != nil {
			return false, err
		}
		switch strings.ToLower(answer) {
		case "y", "yes":
			return true, nil
		case "n", "no":
			return false, nil
		}
		fmt.Println("Please enter y or n.")
	}
}

func printWelcome(remaining int) {
	fmt.Printf("Welcome to the %s!\n", conferenceName)
	fmt.Println("Sessions:")
	for i, session := range sessions {
		fmt.Printf("  %d. %s\n", i+1, session)
	}
	fmt.Printf("Available tickets: %d\n", remaining)
}

func printConfirmation(booking Booking, remaining int) {
	word := "tickets"
	if booking.Tickets == 1 {
		word = "ticket"
	}
	fmt.Printf("Thanks %s %s for booking %d %s.\n", booking.FirstName, booking.LastName, booking.Tickets, word)
	fmt.Printf("Confirmation email address: %s\n", booking.Email)
	fmt.Printf("%d tickets remaining for %s\n", remaining, conferenceName)
}

func printBookings(bookings []Booking) {
	fmt.Println("Current bookings:")
	for i, booking := range bookings {
		word := "tickets"
		if booking.Tickets == 1 {
			word = "ticket"
		}
		fmt.Printf("%d. %s %s - %d %s\n", i+1, booking.FirstName, booking.LastName, booking.Tickets, word)
	}
}

func printSummary(bookings []Booking, remaining int) {
	fmt.Printf("Total bookings: %d\n", len(bookings))
	fmt.Printf("Tickets sold: %d\n", totalTickets-remaining)
	fmt.Printf("Tickets remaining: %d\n", remaining)
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	remaining := totalTickets
	var bookings []Booking

	printWelcome(remaining)

	for remaining > 0 {
		booking, err := readBooking(reader, remaining)
		if err != nil {
			fmt.Println("Input ended. Closing bookings.")
			break
		}

		bookings = append(bookings, booking)
		remaining -= booking.Tickets
		printConfirmation(booking, remaining)
		printBookings(bookings)

		if remaining == 0 {
			fmt.Printf("%s is sold out!\n", conferenceName)
			break
		}

		another, err := askAnother(reader)
		if err != nil || !another {
			break
		}
	}

	printSummary(bookings, remaining)
}
