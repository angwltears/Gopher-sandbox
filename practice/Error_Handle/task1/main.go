package main

import (
	"errors"
	"fmt"
	"math/rand"
	"time"
)

func main() {
	User1 := User{
		Money: 500.0,
	}
	for {
		time.Sleep(500 * time.Millisecond)
		i := rand.Intn(3)
		j := rand.Intn(100)
		switch i {
		case 0:
			err := User1.GetCash(float64(j))
			if err != nil {
				fmt.Println(err.Error())
			}
		case 1:
			err := User1.Balance()
			if err != nil {
				fmt.Println(err.Error())
			}
		case 2:
			err := User1.Pay(float64(j))
			if err != nil {
				fmt.Println(err.Error())
			}
		}
	}
}

type User struct {
	Money float64
}

func Random() bool {
	n := rand.Intn(100)
	if n <= 30 {
		return true
	}
	return false
}
func (u *User) GetCash(a float64) error {
	if ok := Random(); ok {
		return errors.New("ошибка проведения операции")
	}
	if u.Money-a < 0 {
		return errors.New("ошибка недостаточно средств")
	}
	u.Money -= a
	fmt.Println("наличка выдана")
	return nil

}
func (u *User) Balance() error {
	if ok := Random(); ok {
		return errors.New("ошибка проведения операции")
	}
	fmt.Println("Ваш баланс:", u.Money)
	return nil
}

func (u *User) Pay(amount float64) error {
	if ok := Random(); ok {
		return errors.New("ошибка проведения операции")
	}
	if u.Money-amount < 0 {
		return errors.New("ошибка недостаточно средств")
	}
	u.Money -= amount
	fmt.Println("Оплата успешна!")
	return nil
}
