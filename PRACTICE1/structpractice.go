package kayvee

import (
	"fmt"
)

type Contact struct {
	Name      string
	Phone     string
	Email     string
	Favourite bool
}

func People() {
	var contacts []Contact

	for {
		var choice int
		fmt.Println("\n1. Add Contact\n2. list Contact\n3. Delete contacts\n4. Search\n5. Exit")
		fmt.Scanln(&choice)

		switch choice {
		case 1:
			var c Contact
			var favInput string

			fmt.Print("Name: ")
			fmt.Scanln(&c.Name)

			fmt.Print("Phone: ")
			fmt.Scanln(&c.Phone)

			fmt.Print("Email: ")
			fmt.Scanln(&c.Email)

			fmt.Print("Favurite (yes/no): ")
			fmt.Scanln(&c.Favourite)

			if favInput == "yes" {
				c.Favourite = true
			}

			contacts = append(contacts, c)

		case 2:
			for i, c := range contacts {
				fmt.Printf("%d: %s (%s) - %s | Favourite: %t\n",
					i+1, c.Name, c.Phone, c.Email, c.Favourite)
			}

		case 3:
			var index int
			fmt.Print("ENter index to delete: ")
			fmt.Scanln(&index)

			if index > 0 && index <= len(contacts) {
				contacts = DeleteContact(contacts, index-1)
			} else {
				fmt.Println("Invalid index")
			}

		case 4:
			var name string
			fmt.Print("Enter name to search: ")
			fmt.Scanln(&name)

			Search(contacts, name)

		case 5:
			return

		}
	}
}
func DeleteContact(contacts []Contact, index int) []Contact {
	return append(contacts[:index], contacts[index+1:]...)
}

func Search(contacts []Contact, name string) {
	for _, c := range contacts {
		if c.Name == name {
			fmt.Printf("%s (%s) - %s | Favourite: %t\n", c.Name, c.Phone, c.Email, c.Favourite)
			return
		}
	}
	fmt.Println("Contact not found")
}
