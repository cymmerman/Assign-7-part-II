# Bison Up Conference Ticket Booking System

An interactive Go console application for booking tickets to the Bison Up Conference. It uses a fixed array of session names, a `Booking` struct, and a slice of bookings. All customer data in the tests is fictional.

## Requirements

- Go 1.21 or newer

## Run

```
go run .
```

Or build and run:

```
go build -o ticket-booking
./ticket-booking
```

## How it works

- The conference starts with 50 tickets and three sessions shown in the welcome message.
- For each booking the program asks for first name, last name, email and number of tickets.
- Each field is validated when entered and asks again on bad input. Nothing is added to the bookings or taken from inventory until all four fields are valid.
- After each valid booking it prints a confirmation, the remaining tickets, and every booking so far.
- It asks `Book another reservation? (y/n)`. It stops when you answer `n`, when tickets sell out, or when input ends, then prints a final summary.

## Validation rules

| Field | Rejected when |
|-------|---------------|
| First / last name | Blank or only spaces |
| Email | Not in the form `name@domain.tld` |
| Tickets | Not a whole number, zero or negative, or more than the tickets remaining |
| Another reservation | Anything other than y/yes/n/no |

## Testing

`test_output.txt` has a transcript of 10 runs: a successful booking, multiple bookings, blank names, invalid emails, nonnumeric quantities, zero and negative quantities, a request above inventory, an exact sellout, the exit prompt, and input ending early. `screenshots/` holds terminal screenshots of test runs.

## Files

- `main.go` - program source
- `go.mod` - module definition (no external dependencies, so no go.sum)
