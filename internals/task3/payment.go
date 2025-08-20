package task3

import (
	"errors"
	"fmt"
)

type Payment interface {
	Pay(amount int) error
}

type BankPayment struct {
	BankName string
}

type OnlinePayment struct {
	WalletName string
}

type FakePayment struct {
	History []int
}

func Checkout(totalPrices []int, method Payment) error {
	total := 0
	for _, i := range totalPrices {
		total += i
	}

	return method.Pay(total)
}

func (b BankPayment) Pay(amount int) error {
	if amount <= 0 {
		return errors.New("payment gagal! saldo anda tidak mencukupi")
	}
	fmt.Printf("Payment sebesar %d Via %s berhasil!\n", amount, b.BankName)

	return nil
}

func (b OnlinePayment) Pay(amount int) error {
	if amount <= 0 {
		return errors.New("payment gagal! saldo anda tidak mencukupi")
	}
	fmt.Printf("Payment sebesar %d Via %s berhasil!\n", amount, b.WalletName)

	return nil
}

func (f *FakePayment) Pay(amount int) error {
	if amount <= 0 {
		return errors.New("pembayaran tidak valid")
	}
	f.History = append(f.History, amount)
	return nil
}
