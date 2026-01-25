package lib

import (
	"errors"
	"sync"
	"time"
)

type Book struct {
	Title             string     `json:"title"`
	Author            string     `json:"author"`
	Pages             int        `json:"pages"`
	IsFinished        bool       `json:"isFinished"`
	AddingTime        time.Time  `json:"addingTime"`
	FinishReadingTime *time.Time `json:"finishReadingTime"`
}
type Lib struct {
	booklist map[string]*Book
	mtx      sync.RWMutex
}

func NewLib() *Lib {
	return &Lib{
		booklist: make(map[string]*Book),
	}
}
func (l *Lib) AddBook(t string, a string, p int) error {
	l.mtx.Lock()
	defer l.mtx.Unlock()
	if t != "" && a != "" && p > 0 && l.booklist[t] == nil {
		l.booklist[t] = &Book{
			Title:             t,
			Author:            a,
			Pages:             p,
			IsFinished:        false,
			AddingTime:        time.Now(),
			FinishReadingTime: nil,
		}
		return nil

	}
	return errors.New("invalid parameters or book already exists")
}
func (l *Lib) CompleteBook(t string) error {
	l.mtx.Lock()
	defer l.mtx.Unlock()
	if l.booklist[t] != nil {
		l.booklist[t].IsFinished = true
		return nil
	}
	return errors.New("book does not exist")
}
func (l *Lib) GetBook(t string) (Book, error) {
	l.mtx.RLock()
	defer l.mtx.RUnlock()
	if l.booklist[t] != nil {
		return *l.booklist[t], nil
	}
	return Book{}, errors.New("book does not exist")
}
func (l *Lib) GetAllBooks() []Book {
	bookList := []Book{}
	l.mtx.RLock()
	defer l.mtx.RUnlock()
	for _, b := range l.booklist {
		bookList = append(bookList, *b)
	}
	return bookList
}
func (l *Lib) DeleteBook(t string) error {
	l.mtx.Lock()
	defer l.mtx.Unlock()
	if l.booklist[t] != nil {
		delete(l.booklist, t)
		return nil
	}
	return errors.New("book does not exist")
}
