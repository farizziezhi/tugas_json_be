package main

import (
	"encoding/json"
	"fmt"
)

type Mahasiswa struct {
	Id     int    `json:"id"`
	Name   string `json:"name"`
	NIM    string `json:"nim"`
	Gender string `json:"gender"`
}

func decode(inputJson string, m *Mahasiswa) error {
	err := json.Unmarshal([]byte(inputJson), m)
	return err
}

func encode(m *[]Mahasiswa) ([]byte, error) {
	jsonString, err := json.Marshal(m)
	return jsonString, err
}

func main() {
	inputJson := `{
		"id": 1,
		"name": "Abdul",
		"nim": "121212",
		"gender": "male"
	}`

	var m Mahasiswa

	err := decode(inputJson, &m)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Printf("ID: %d\nName: %s\nNIM: %s\nGender: %s\n", m.Id, m.Name, m.NIM, m.Gender)

	fmt.Println()
	fmt.Println()

	mahasiswaBaru := []Mahasiswa{
		{Id: 2, Name: "Arman", NIM: "121213", Gender: "male"},
		{Id: 3, Name: "Rizky", NIM: "121214", Gender: "male"},
		{Id: 4, Name: "Riri", NIM: "121215", Gender: "female"},
		{Id: 5, Name: "Rara", NIM: "121216", Gender: "female"},
		{Id: 6, Name: "Rahmat", NIM: "121217", Gender: "male"},
	}
	jsonMahasiswa, err := encode(&mahasiswaBaru)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(jsonMahasiswa))
}