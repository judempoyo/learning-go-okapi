package main

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("book not found")

func main() {

	err1 := errors.New("book not found")
	err2 := errors.New("book not found")
	var id int

	fmt.Println(err1 == err2)
	
	err1 = ErrNotFound
	err2= ErrNotFound

	fmt.Println(err1 == err2)
	fmt.Println("---------------------------------")
	fmt.Println("Enter the book id : ")
	fmt.Scan(&id)

	_,err := Find(int(id)) 

	if errors.Is(err,ErrNotFound) {
		fmt.Println(err)
		fmt.Println("no book  found")
	}
	
	fmt.Println("book  found")
}

func checkId (id int) (*int, error) {
	if id <= 0 {
		return nil, ErrNotFound
	}
	return &id, nil
}

func Find (id int) (*int, error) {
	b, err := checkId(id)

	if err != nil {
		err = fmt.Errorf("find book %w", err) 
		//fmt.Print(err.Error())
		return nil, err
	}

	return b,nil
}