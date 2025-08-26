package main

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io/ioutil"
	"os"
)

type User struct {
	Name string `json:"name,omitempty"`
	Age  int    `json:"age"`
}

type Book struct {
	Title string `xml:"title,omitempty"`
	Year  int    `xml:"year"`
}

type Library struct {
	Books []Book `xml:"book"`
}

func main() {
	fmt.Println("JSON")
	file, err := os.Open("User.json")
	if err != nil {
		fmt.Println("Произошла ошибка, не смогли открыть файл")
	}
	info, err := ioutil.ReadAll(file)
	if err != nil {
		fmt.Println("Ошибка! Невозможно прочитать")
	}
	var people []User
	if err := json.Unmarshal(info, &people); err != nil {
		fmt.Println("Немогу запарсить!")
	}
	for i := range people {
		people[i].Age++
	}
	for _, users := range people {
		fmt.Printf("Имя: %s, Возраст: %d\n", users.Name, users.Age)
	}
	file.Close()
	fmt.Println("\nXML")

	xmlFile, err := os.Open("books.xml")
	if err != nil {
		fmt.Println("Не смогли открыть файл")
	}
	defer xmlFile.Close()
	info1, err := ioutil.ReadAll(xmlFile)
	if err != nil {
		fmt.Println("Ошибка! Невозможно прочитать")
	}
	var library Library
	err = xml.Unmarshal(info1, &library)
	if err != nil {
		fmt.Println("Не смогли запарсить!")
	}
	for i := range library.Books {
		library.Books[i].Year++
	}
	for _, book := range library.Books {
		fmt.Printf("Название: %s, Год: %d\n", book.Title, book.Year)
	}
}
