package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Prodact struct {
	Name  string  `json:"Name"`
	Price float32 `json:"Price"`
}

var jadval []Prodact

func maxsulot(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "aplication/json")
	switch r.Method {
	case "Get":
		json.NewEncoder(w).Encode(jadval)
	case "POST":
		var p Prodact
		err := json.NewDecoder(r.Body).Decode(&p)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		jadval = append(jadval, p)
		json.NewEncoder(w).Encode(p)
	default:
		http.Error(w, "bunaqa metod mavjud emas", http.StatusMethodNotAllowed)
	}
}
func main() {
	http.HandleFunc("/Prodact", maxsulot)
	fmt.Println("server ishlayapti")
	http.ListenAndServe(":8080", nil)
}
