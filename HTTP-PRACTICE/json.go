package kayvee

import (
	"encoding/json"
	"fmt"
)

type Product struct {
	Name  string   `json:"name"`
	Price float64  `json:"price"`
	Tags  []string `json:"tags"`
}

func SampleProd() {
	product := Product{
		Name:  "Abigail",
		Price: 50.99,
		Tags:  []string{"Hello"},
	}

	jsonData, err := json.Marshal(product) //marshalling
	if err != nil {
		fmt.Println("err marshalling:", err)
		return
	}
	fmt.Println(string(jsonData))
}

func ProdName(input []byte) {
	var prod Product

	err := json.Unmarshal(input, &prod)
	if err != nil {
		fmt.Println("error unmarshalling", err)
		return
	}
	fmt.Printf("Decoded Prod: %+v\n", prod)
}

type UserProduct struct {
	Name string   `json:"name"`
	Tags []string `json:"tags"`
}
