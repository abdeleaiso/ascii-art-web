package handlers

import (
	"errors"
	"net/http"

	"ascii-art-web/asciiart"
	"ascii-art-web/errs"
)

const maxDataSize int64 = 102400

func isValidBanner(banner string) bool {
	return banner == "shadow.txt" || banner == "standard.txt" || banner == "thinkertoy.txt"
}

func ParseFormInput(w http.ResponseWriter, r *http.Request) ([]string, []string, error) {
	// get data
	message, messageExist := r.PostForm["data"]
	banner, bannerExist := r.PostForm["font"]

	if !messageExist {
		return nil, nil, errs.ErrInvalidInput
	}

	if !bannerExist || len(banner) == 0 || !isValidBanner(banner[0]) {
		return nil, nil, errs.ErrInvalidBanner
	}
	return message, banner, nil
}

func maxInputSize(w http.ResponseWriter, r *http.Request, maxDataSize int64) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxDataSize)
	// parse form
	err := r.ParseForm()
	if err != nil {
		var maxBytesErr *http.MaxBytesError

		if errors.As(err, &maxBytesErr) {
			return errs.ErrRequestTooLarge
		}

		return errs.ErrInvalidRequest
	}
	return nil
}

func (h *templateHandler) GenerateAscii(w http.ResponseWriter, r *http.Request) {

	tmpl := h.templates.Lookup("home.html")
	if tmpl == nil {
		http.Error(w, "template not found", http.StatusNotFound)
		return
	}

	err := maxInputSize(w, r, maxDataSize)
	if err != nil {
		http.Error(w, "Bad request: "+err.Error(), http.StatusBadRequest)
		return
	}

	message, banner, err := ParseFormInput(w, r)
	if err != nil {
		http.Error(w, "Bad request: "+err.Error(), http.StatusBadRequest)
		return
	}

	asciiart, err := asciiart.PrintGraphicRepresentation(message[0], "banners/"+banner[0])
	if err != nil {
		if errors.Is(err, errs.ErrInvalidInput) {
			http.Error(w, "Bad request: "+err.Error(), http.StatusBadRequest)
			return
		} else {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}

	err = tmpl.Execute(w, asciiart)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}
