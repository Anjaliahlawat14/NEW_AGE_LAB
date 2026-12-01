package main

import "fmt"

type Book struct {
	Title  string
	Price  float64
	Copies int
}

func (b Book) TotalValue() float64 {
	return b.Price * float64(b.Copies)
}

func (b *Book) ApplyDiscount(percent float64) {
	b.Price = b.Price - (b.Price * percent / 100)
}
func main() {
	book1 := Book{
		Title:  "Python Fundamentals",
		Price:  400,
		Copies: 5,
	}

	book2 := Book{
		Title:  "Java Programming",
		Price:  700,
		Copies: 10,
	}
	fmt.Println("Book 1:", book1.Title)
	fmt.Println("Total Value:", book1.TotalValue())

	fmt.Println("Book 2:", book2.Title)
	fmt.Println("Total Value:", book2.TotalValue())

	book1.ApplyDiscount(10)

	fmt.Println("\n Book 1 after 10% Discount:")
	fmt.Println("New Price:", book1.Price)
	fmt.Println("New Total Value:", book1.TotalValue())
}
