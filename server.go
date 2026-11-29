package main

import (
	"fmt"
	"html/template"
	"net/http"
	"os"
	"strings"
)

func main() {
	//serve api on / route
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		t, err := template.ParseFiles("./templates/index.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		e := t.Execute(w, "")
		if e != nil {
			fmt.Println("Error:", e)
			return
		}
	})

	http.HandleFunc("/ascii-art", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not Allowed:", http.StatusMethodNotAllowed)
			return
		}
		data := r.FormValue("data")
		font := r.FormValue("font")
		banner, err := os.ReadFile(font)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		str := strings.ReplaceAll(string(banner), "\\n", "\n")
		lines := strings.Split(str, "\n")
		res := TransformToAscii(data, lines)
		fmt.Println(res)
	})

	port := ":8080"
	fmt.Println("Server is running on port" + port)
	err := http.ListenAndServe(port, nil)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
}
