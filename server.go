package main

import (
	"fmt"
	"html/template"
	"net/http"
	"os"
	"strings"
)

type PageData struct {
	Ascii string
}

func HandleParse(w http.ResponseWriter) (*template.Template, error){
	t, err := template.ParseFiles("./templates/index.html")
	if err != nil {
		return t, err
	}
	return t, nil
}

func main() {
	//serve api on / route
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		t,_ := HandleParse(w)
		d := PageData{
			Ascii: "",
		}
		e := t.Execute(w, d)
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
		validfiles := []string{"shadow.txt", "standard.txt", "thinkertoy.txt"}
		found := false
		for _, v := range validfiles {
			if font == v {
				found = true
			}
		}
		if !found {
			fmt.Println("Error: file not exists")
			return
		}
		banner, err := os.ReadFile(font)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		str := strings.ReplaceAll(string(banner), "\r\n", "\n")
		lines := strings.Split(str, "\n")
		res := TransformToAscii(data, lines)
		t,_ := HandleParse(w)
		d := PageData{
			Ascii: res,
		}
		err = t.Execute(w, d)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

	})

	port := ":8080"
	fmt.Println("Server is running on port" + port)
	err := http.ListenAndServe(port, nil)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
}