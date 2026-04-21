package main

import (
	"io"
	"net/http"
	"os"
	"path"
)

func uploaderHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.FormValue("userid")
	file, header, err := r.FormFile("avatarFile")
	if err != nil {
		io.WriteString(w, err.Error())
		return
	}
	
	data, err := io.ReadAll(file)
	if err != nil {
		io.WriteString(w, err.Error())
		return
	}

	filename := path.Join("avatars", userID+path.Ext(header.Filename))
	err = os.WriteFile(filename, data, 0664)
	if err != nil {
		io.WriteString(w, err.Error())
		return
	}

	io.WriteString(w, "successful")
}
