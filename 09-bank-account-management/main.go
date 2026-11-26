package main

import (
	"errors"
	"fmt"
)

type Account struct {
	AccountNumber string
	Balance       float64
	OwnerName     string
}

func (account *Account) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("negative amount")
	}
	account.Balance += amount
	fmt.Println("Account Balance:", account.Balance)
	return nil
}

func (account *Account) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("negative amount")
	}
	if amount > account.Balance {
		return fmt.Errorf("insufficient balance: $%.2f", account.Balance)
	}
	account.Balance -= amount
	fmt.Println("Account Balance:", account.Balance)
	return nil
}

func (account *Account) GetBalance() float64 {
	return account.Balance
}

func (account *Account) String() string {
	return fmt.Sprintf("Account Number: %s, Balance: %.2f, Owner: %s",
		account.AccountNumber, account.Balance, account.OwnerName)
}

type SavingsAccount struct {
	Account
	InterestRate float64
}

func (account *SavingsAccount) AddInterest() {
	interest := account.InterestRate * account.Balance // promoted from Account
	fmt.Printf("Add Interest $%.2f to savings account: %s.\n", interest, account.AccountNumber)
	err := account.Deposit(interest)
	if err != nil {
		fmt.Printf("AddInterest: Error %v depositing interest to savings account: %s.\n",
			err, account.AccountNumber)
	}
}

type OverdraftAccount struct {
	Account
	OverdraftLimit float64
}

func (account *OverdraftAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("negative amount")
	}
	// allow withdrawal up to Balance + OverdraftLimit
	if (account.Balance + account.OverdraftLimit) < amount {
		return fmt.Errorf("withdrawal of $%.2f exceeds limit for %s. "+
			"Available including overdraft $%.2f",
			amount,
			account.AccountNumber,
			account.Balance+account.OverdraftLimit)
	}
	account.Balance -= amount // can have negative balance
	fmt.Printf("New Account Balance: %.2f\n", account.Balance)
	return nil
}

func main() {
	fmt.Println("Starting...")

	savings := SavingsAccount{
		Account: Account{
			AccountNumber: "123456789",
			Balance:       1000.00,
			OwnerName:     "John Doe",
		},
		InterestRate: 0.02,
	}

	fmt.Println("\nSavings Account Operations")
	fmt.Println(savings.Account.String())

	err := savings.Deposit(200)
	if err != nil {
		fmt.Printf("Error depositing to savings account. %v\n", err)
	}
	savings.AddInterest()
	err = savings.Withdraw(50)
	if err != nil {
		fmt.Printf("Error withdrawing savings account. %v\n", err)
	}

	fmt.Println("\nFinal Savings Account Details: ", savings.Account.String())
}
