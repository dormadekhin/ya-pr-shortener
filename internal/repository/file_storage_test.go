package repository

import (
	"os"
	"path/filepath"
	"shortener/internal/model"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFileStorage_SaveLoad(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "1.json")
	fs1 := newFileStorage(tmpFile)
	links := []model.Link{
		{
			Code: "ex1",
			Href: "http://example1.com",
		},
		{
			Code: "ex2",
			Href: "http://example2.com",
		},
	}
	for _, link := range links {
		err := fs1.save(link)
		require.NoError(t, err)
	}

	fs2 := newFileStorage(tmpFile)
	loadedLinks, err := fs2.load()
	require.NoError(t, err)
	assert.ElementsMatch(t, links, loadedLinks)

	newLink := model.Link{
		Code: "ex3",
		Href: "http://example3.com",
	}
	links = append(links, newLink)
	err = fs2.save(newLink)
	require.NoError(t, err)

	fs3 := newFileStorage(tmpFile)
	loadedLinks, err = fs3.load()
	require.NoError(t, err)
	assert.ElementsMatch(t, links, loadedLinks)
}

func TestFileStorage_Load_NoData(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "not_exist_file.json")
	fs1 := newFileStorage(tmpFile)
	links, err := fs1.load()
	require.NoError(t, err)
	assert.Empty(t, links)

	tmpFile = filepath.Join(tmpDir, "empty.json")
	err = os.WriteFile(tmpFile, []byte(""), 0644)
	require.NoError(t, err)
	fs2 := newFileStorage(tmpFile)
	links, err = fs2.load()
	require.NoError(t, err)
	assert.Empty(t, links)
}

func TestFileStorage_Load_BrokenFile(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "broken.json")
	err := os.WriteFile(tmpFile, []byte("{123"), 0644)
	require.NoError(t, err)
	fs := newFileStorage(tmpFile)
	links, err := fs.load()
	require.Error(t, err)
	assert.Empty(t, links)
}

func TestFileStorage_Save_WriteError(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "notExistsDir", "file.json")
	fs := newFileStorage(tmpFile)
	err := fs.save(model.Link{
		Code: "ex1",
		Href: "http://example.com",
	})
	require.Error(t, err)
	assert.Empty(t, fs.links)
}
