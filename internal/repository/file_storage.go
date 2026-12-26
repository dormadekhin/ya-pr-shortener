package repository

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"os"
	"shortener/internal/model"
	"uuid"
)

type fileLink struct {
	UUID        string `json:"uuid"`
	ShortURL    string `json:"short_url"`
	OriginalURL string `json:"original_url"`
}

type fileStorage struct {
	links    []fileLink
	filename string
}

func (f *fileStorage) save(link model.Link) error {
	fl := fileLink{
		UUID:        uuid.New().String(),
		ShortURL:    link.Code,
		OriginalURL: link.Href,
	}
	data := append(f.links, fl)
	jsonBytes, err := json.Marshal(data, jsontext.Multiline(true))
	if err != nil {
		return err
	}
	err = os.WriteFile(f.filename, jsonBytes, 0644)
	if err != nil {
		return err
	}
	f.links = data
	return nil
}

func (f *fileStorage) load() ([]model.Link, error) {
	fileBytes, err := os.ReadFile(f.filename)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	if len(fileBytes) == 0 {
		return nil, nil
	}

	var fileLinks []fileLink
	err = json.Unmarshal(fileBytes, &fileLinks)
	if err != nil {
		return nil, err
	}
	f.links = fileLinks
	links := make([]model.Link, 0, len(fileLinks))
	for _, fl := range fileLinks {
		links = append(links, model.Link{
			Code: fl.ShortURL,
			Href: fl.OriginalURL,
		})
	}
	return links, nil
}

func newFileStorage(filename string) *fileStorage {
	return &fileStorage{
		filename: filename,
	}
}
