package main

import "fmt"

type Contact struct {
	ID    int
	Name  string
	Email string
	Phone string
}

var contacts []Contact
var contactIndexByName map[string]int
var nextId int = 0

func init() {
	contacts = make([]Contact, 0)
	contactIndexByName = make(map[string]int)
}

func addContact(name, email, phone string) {
	if _, exists := contactIndexByName[name]; exists {
		fmt.Printf("Contact with name %s already exists\n", name)
		return
	}

	newContact := Contact{
		ID:    nextId,
		Name:  name,
		Email: email,
		Phone: phone,
	}
	nextId++
	contacts = append(contacts, newContact)
	contactIndexByName[name] = newContact.ID
	fmt.Printf("Contact with name %s added\n", name)
}

func findContact(name string) *Contact {
	index, exists := contactIndexByName[name]
	if exists {
		return &contacts[index]
	}
	return nil
}

func listContacts() {
	fmt.Printf("Listing all contacts\n")
	if len(contacts) == 0 {
		fmt.Println("No contacts found")
		return
	}
	for _, contact := range contacts {
		fmt.Printf("ID: %d, Name: %s, Email: %s\n", contact.ID, contact.Name, contact.Email)
	}
	fmt.Printf("\n")
}
func main() {
	addContact("jame", "jame@example.com", "111-2222")
	addContact("jme", "jme@example.com", "111-222")
	addContact("jae", "jae@example.com", "11-2222")
	addContact("jam", "jam@example.com", "11-222")
	addContact("jame", "jame@example.com", "111-2222")
	listContacts()
	jame := findContact("jame")
	if jame != nil {
		fmt.Printf("Found jame: %s\n", jame.Name)
	}
}
