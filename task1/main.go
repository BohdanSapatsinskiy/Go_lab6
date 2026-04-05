package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Client struct {
	Name          string
	Surname       string
	AccountNumber int
	cDeposit      float64
	cCredit       float64
	Logs          []string
	mu            sync.Mutex
}

func NewClient(name, surname string, acc int) *Client {
	return &Client{
		Name:          name,
		Surname:       surname,
		AccountNumber: acc,
		Logs:          []string{},
	}
}

func (c *Client) SetDeposit(amount float64) {
	c.mu.Lock()
	c.cDeposit = amount
	c.mu.Unlock()
}

func (c *Client) SetCredit(amount float64) {
	c.mu.Lock()
	c.cCredit = amount
	c.mu.Unlock()
}

func (c *Client) AddLog(log string) {
	c.mu.Lock()
	c.Logs = append(c.Logs, log)
	c.mu.Unlock()
}

func (c *Client) PrintInfo() {
	c.mu.Lock()
	name := c.Name
	surname := c.Surname
	acc := c.AccountNumber
	dep := c.cDeposit
	cred := c.cCredit
	c.mu.Unlock()

	fmt.Println("\n------ Клієнт ------")
	fmt.Println("Ім'я:", name)
	fmt.Println("Прізвище:", surname)
	fmt.Println("Рахунок:", acc)
	fmt.Println("Депозит:", dep)
	fmt.Println("Кредит:", cred)
	fmt.Println("--------------------")
}

func (c *Client) CheckActivity() {
	c.mu.Lock()
	logsCopy := make([]string, len(c.Logs))
	copy(logsCopy, c.Logs)
	c.mu.Unlock()

	if len(logsCopy) == 0 {
		fmt.Println("Логи порожні для", c.Surname)
		return
	}
	fmt.Println("\n[Логи клієнта", c.Surname, "]")
	for _, log := range logsCopy {
		fmt.Println(log)
	}
}

type Bank struct {
	Name      string
	bankMoney float64
	Clients   []*Client
	mu        sync.Mutex
}

func NewBank(name string, money float64) *Bank {
	return &Bank{
		Name:      name,
		bankMoney: money,
	}
}

func (b *Bank) AddClient(c *Client) {
	b.mu.Lock()
	b.Clients = append(b.Clients, c)
	b.mu.Unlock()
}

func (b *Bank) FindBySurname(surname string) *Client {
	for _, c := range b.Clients {
		if c.Surname == surname {
			return c
		}
	}
	return nil
}

func (b *Bank) FindByAccount(acc int) *Client {
	for _, c := range b.Clients {
		if c.AccountNumber == acc {
			return c
		}
	}
	return nil
}

func depositWorker(c *Client) {
	for {
		time.Sleep(1 * time.Second)
		amount := rand.Float64() * 100

		c.mu.Lock()
		if c.cDeposit <= 0 {
			c.Logs = append(c.Logs, "Депозит завершено")
			c.mu.Unlock()
			return
		}
		if c.cDeposit >= amount {
			c.cDeposit -= amount
			c.Logs = append(c.Logs, fmt.Sprintf("Зняв депозит: %.2f", amount))
		}
		c.mu.Unlock()
	}
}

func creditWorker(c *Client) {
	for {
		time.Sleep(1 * time.Second)
		amount := rand.Float64() * 100

		c.mu.Lock()
		if c.cCredit <= 0 {
			c.Logs = append(c.Logs, "Кредит погашено")
			c.mu.Unlock()
			return
		}
		if c.cCredit >= amount {
			c.cCredit -= amount
			c.Logs = append(c.Logs, fmt.Sprintf("Погасив кредит: %.2f", amount))
		}
		c.mu.Unlock()
	}
}

func readString(prompt string) string {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print(prompt)
		text, _ := reader.ReadString('\n')
		text = strings.TrimSpace(text)
		if text != "" {
			return text
		}
		fmt.Println("Поле не може бути порожнім!")
	}
}

func readInt(prompt string) int {
	for {
		input := readString(prompt)
		value, err := strconv.Atoi(input)
		if err == nil {
			return value
		}
		fmt.Println("Введіть число!")
	}
}

func readFloat(prompt string) float64 {
	for {
		input := readString(prompt)
		value, err := strconv.ParseFloat(input, 64)
		if err == nil {
			return value
		}
		fmt.Println("Введіть число!")
	}
}

func main() {
	rand.Seed(time.Now().UnixNano())
	var banks []*Bank

	for {
		fmt.Println("\n1. Створити банк")
		fmt.Println("2. Створити клієнта (кредит)")
		fmt.Println("3. Створити клієнта (депозит)")
		fmt.Println("4. Пошук за прізвищем")
		fmt.Println("5. Пошук за рахунком")
		fmt.Println("6. Перевірити активність клієнта")
		fmt.Println("7. Завершення")

		choice := readInt("Оберіть пункт: ")

		switch choice {

		case 1:
			name := readString("Назва банку: ")
			money := readFloat("Кошти банку: ")
			b := NewBank(name, money)
			banks = append(banks, b)
			fmt.Println("Банк створено!")

		case 2, 3:
			if len(banks) == 0 {
				fmt.Println("Ще немає банків, спочатку створіть банк!")
				continue
			}

			fmt.Println("Список банків:")
			for i, b := range banks {
				fmt.Printf("%d: %s\n", i, b.Name)
			}
			bankIndex := readInt("Виберіть банк (номер): ")
			if bankIndex < 0 || bankIndex >= len(banks) {
				fmt.Println("Невірний вибір банку")
				continue
			}
			bank := banks[bankIndex]

			name := readString("Ім'я: ")
			surname := readString("Прізвище: ")
			acc := readInt("Номер рахунку: ")

			c := NewClient(name, surname, acc)

			if choice == 2 { 
				amount := readFloat("Сума кредиту: ")
				c.SetCredit(amount)
				bank.AddClient(c)
				go creditWorker(c)
				fmt.Println("Клієнта створено (кредит)!")
			} else {
				amount := readFloat("Сума депозиту: ")
				c.SetDeposit(amount)
				bank.AddClient(c)
				go depositWorker(c)
				fmt.Println("Клієнта створено (депозит)!")
			}

		case 4:
			surname := readString("Введіть прізвище: ")
			found := false
			for _, b := range banks {
				c := b.FindBySurname(surname)
				if c != nil {
					c.PrintInfo()
					found = true
					break
				}
			}
			if !found {
				fmt.Println("Клієнта не знайдено")
			}

		case 5:
			acc := readInt("Введіть номер рахунку: ")
			found := false
			for _, b := range banks {
				c := b.FindByAccount(acc)
				if c != nil {
					c.PrintInfo()
					found = true
					break
				}
			}
			if !found {
				fmt.Println("Клієнта не знайдено")
			}

		case 6:
			surname := readString("Введіть прізвище для перевірки активності: ")
			found := false
			for _, b := range banks {
				c := b.FindBySurname(surname)
				if c != nil {
					c.CheckActivity()
					found = true
					break
				}
			}
			if !found {
				fmt.Println("Клієнта не знайдено")
			}

		case 7:
			fmt.Println("Завершення програми...")
			return

		default:
			fmt.Println("Невірний вибір")
		}
	}
}