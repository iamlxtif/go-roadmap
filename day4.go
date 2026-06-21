package main

import (
	"fmt"
	"errors"
)

type Notifier interface {
	Send(message string) error
}

type EmailNotifier struct {
	Email string 
}

func (e EmailNotifier) Send(message string) error {
	if message == ""{
		return errors.New("message is empty")
	}
	fmt.Printf("Sending email to <%s>: <%s>\n", e.Email, message)
	return nil
}

type SMSNotifier struct {
	PhoneNumber string
}

func (s SMSNotifier) Send(message string) error {
	if message == "" {
		return errors.New("message is empty")
	}
	fmt.Printf("Sending SMS to <%s>: <%s>\n", s.PhoneNumber, message)
	return nil
}

func notifyAll(notifiers []Notifier, message string) {
	for _, notifier := range notifiers {
		err := notifier.Send(message)
		if err != nil {
			fmt.Println("error:", err)
		}
	}
}

func main() {
	e := EmailNotifier{Email: "abdelatifguendouz72@gmail.com"}
	s := SMSNotifier{PhoneNumber: "+213 555 50 09 99"}

	n := []Notifier{e, s}

	notifyAll(n, "Your OTP code is: 9834")
	notifyAll(n, "")
}