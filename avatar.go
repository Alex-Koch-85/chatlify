package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// ErrNoAvatarURL is the error which is returned when the
// Avatar instance is unable to provide an avatar URL.
var ErrNoAvatarURL = errors.New("chat: unable to get an avatar URL")

// Avatar represents types capable of representing user profile pictures.
type Avatar interface{
	// GetAvatarURL gets the avatar URL for the specified client,
	// or returns an error when something goes wrong.
	// ErrNoAvatarURL is returned if the object is unable to get
	// a URL for the specified client
	GetAvatarURL(ChatUser) (string, error)
}

type TryAvatars []Avatar

func (a TryAvatars) GetAvatarURL(u ChatUser) (string, error) {
	for _, avatar := range a {
		if url, err := avatar.GetAvatarURL(u); err == nil {
			return url, nil
		}
	}
	return "", ErrNoAvatarURL
}

type AuthAvatar struct {}
var UseAuthAvatar AuthAvatar
func (_ AuthAvatar) GetAvatarURL(u ChatUser) (string, error) {
	url := u.AvatarURL()	
	if len(url) > 0 {
			return url, nil
	}
	return "", ErrNoAvatarURL
}

type GravatarAvatar struct{}
var UseGravatarAvatar GravatarAvatar
func(_ GravatarAvatar) GetAvatarURL(u ChatUser) (string, error) {
	return "//www.gravatar.com/avatar/" + u.UniqueID(), nil
}

type FileSystemAvatar struct{}
var UseFileSystemAvatar FileSystemAvatar
func (_ FileSystemAvatar) GetAvatarURL(u ChatUser) (string, error) {
	files, err := os.ReadDir("avatars")
	if err != nil {
		return "", ErrNoAvatarURL
	}
	for _, file := range files {
		if file.IsDir() {
			continue
		}
		fileName := file.Name()
		if u.UniqueID() == strings.TrimSuffix(fileName, filepath.Ext(fileName)) {
			return "/avatars/" + fileName, nil
		}
	}
	return "", ErrNoAvatarURL
}
