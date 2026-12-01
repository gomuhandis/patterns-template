package main

import "fmt"

type Iterator[T any] interface {
	HasNext() bool
	Next() T
}

type Collection[T any] interface {
	GetIterator() Iterator[T]
}

type Song struct {
	Title, Artist string
	Duration      int 
}

type Playlist struct{ songs []Song }

func (p *Playlist) Add(s Song) { p.songs = append(p.songs, s) }

func (p *Playlist) GetIterator() Iterator[Song] { return &SongIterator{songs: p.songs} }

type SongIterator struct {
	songs []Song
	pos   int
}

func (it *SongIterator) HasNext() bool {
	 return it.pos < len(it.songs) 
	}

func (it *SongIterator) Next() Song {
	s := it.songs[it.pos]
	it.pos++
	return s
}

func main() {
	p := &Playlist{}
	p.Add(Song{"Bohemian Rhapsody", "Queen", 354})
	p.Add(Song{"Hotel California", "Eagles", 391})
	p.Add(Song{"Imagine", "John Lennon", 183})
	p.Add(Song{"Billie Jean", "Michael Jackson", 294})
	p.Add(Song{"Yesterday", "The Beatles", 125})

	for it := p.GetIterator(); it.HasNext(); {
		s := it.Next()
		fmt.Printf("%s - %s (%d:%02d)\n", s.Title, s.Artist, s.Duration/60, s.Duration%60)
	}
}