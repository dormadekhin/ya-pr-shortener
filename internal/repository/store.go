package repository

import (
	"shortener/internal/model"
	"sync"
)

type Store struct {
	mu          sync.RWMutex
	storage     *fileStorage
	linksByCode map[string]model.Link
	codesByURL  map[string]string
}

func NewStore(filename string) (*Store, error) {
	st := &Store{
		linksByCode: make(map[string]model.Link),
		codesByURL:  make(map[string]string),
	}
	fs := newFileStorage(filename)
	links, err := fs.load()
	if err != nil {
		return nil, err
	}
	st.storage = fs
	for _, link := range links {
		st.linksByCode[link.Code] = link
		st.codesByURL[link.Href] = link.Code
	}
	return st, nil
}

func (st *Store) Add(link model.Link) (string, bool, error) {
	st.mu.Lock()
	defer st.mu.Unlock()
	savedCode, urlExists := st.codesByURL[link.Href]
	if urlExists {
		return savedCode, true, nil
	}
	_, codeTaken := st.linksByCode[link.Code]
	if codeTaken {
		return "", false, nil
	}
	err := st.storage.save(link)
	if err != nil {
		return "", false, err
	}
	st.linksByCode[link.Code] = link
	st.codesByURL[link.Href] = link.Code
	return link.Code, true, nil
}

func (st *Store) Get(code string) (string, bool) {
	st.mu.RLock()
	defer st.mu.RUnlock()
	link, ok := st.linksByCode[code]
	return link.Href, ok
}
