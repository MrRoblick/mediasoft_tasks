package ui

import (
	"bufio"
	"fmt"
	"mediasoft_tasks/internal/domain"
	"os"
	"strconv"
	"strings"
)

type EmployeeManager interface {
	Add(name string, age int, position string, salary int) (*domain.Employee, error)
	Delete(id int) error
	List() []*domain.Employee
}

type ConsoleUI struct {
	manager EmployeeManager
	scanner *bufio.Scanner
}

func NewConsoleUI(manager EmployeeManager) *ConsoleUI {
	return &ConsoleUI{
		manager: manager,
		scanner: bufio.NewScanner(os.Stdin),
	}
}

func (ui *ConsoleUI) Run() {
	for {
		ui.printMenu()
		cmd := ui.readString("Выберите действие: ")

		switch cmd {
		case "1":
			ui.handleAdd()
		case "2":
			ui.handleDelete()
		case "3":
			ui.handleList()
		case "4":
			fmt.Println("Завершение работы программы. Всего доброго!")
			return
		default:
			fmt.Println("[-] Неизвестная команда. Попробуйте еще раз.")
		}
		fmt.Println(strings.Repeat("-", 30))
	}
}

func (ui *ConsoleUI) printMenu() {
	fmt.Println("\n=== МЕНЮ СИСТЕМЫ ===")
	fmt.Println("1 - Добавить нового сотрудника")
	fmt.Println("2 - Удалить сотрудника")
	fmt.Println("3 - Вывести список сотрудников")
	fmt.Println("4 - Выйти из программы")
}

func (ui *ConsoleUI) handleAdd() {
	fmt.Println("\n--- Добавление сотрудника ---")
	name := ui.readString("Имя: ")
	age := ui.readInt("Возраст: ")
	position := ui.readString("Позиция: ")
	salary := ui.readInt("Зарплата: ")

	emp, err := ui.manager.Add(name, age, position, salary)
	if err != nil {
		fmt.Printf("[-] Ошибка добавления: %v\n", err)
		return
	}
	fmt.Printf("[+] Сотрудник успешно добавлен! Назначен ID: %d\n", emp.ID)
}

func (ui *ConsoleUI) handleDelete() {
	fmt.Println("\n--- Удаление сотрудника ---")
	if len(ui.manager.List()) == 0 {
		fmt.Println("[-] Список сотрудников пуст. Удалять некого.")
		return
	}

	id := ui.readInt("Введите ID сотрудника для удаления: ")
	err := ui.manager.Delete(id)
	if err != nil {
		fmt.Printf("[-] Ошибка: %v\n", err)
		return
	}
	fmt.Println("[+] Сотрудник успешно удален.")
}

func (ui *ConsoleUI) handleList() {
	fmt.Println("\n--- Список сотрудников ---")
	employees := ui.manager.List()
	if len(employees) == 0 {
		fmt.Println("Сотрудников пока нет.")
		return
	}

	fmt.Printf("%-5s | %-20s | %-7s | %-15s | %-10s\n", "ID", "Имя", "Возраст", "Позиция", "Зарплата")
	fmt.Println(strings.Repeat("-", 65))
	for _, e := range employees {
		fmt.Printf("%-5d | %-20s | %-7d | %-15s | %-10d\n", e.ID, e.Name, e.Age, e.Position, e.Salary)
	}
}

func (ui *ConsoleUI) readString(prompt string) string {
	for {
		fmt.Print(prompt)
		if ui.scanner.Scan() {
			text := strings.TrimSpace(ui.scanner.Text())
			if text != "" {
				return text
			}
			fmt.Println("[-] Поле не может быть пустым.")
		}
	}
}

func (ui *ConsoleUI) readInt(prompt string) int {
	for {
		input := ui.readString(prompt)
		val, err := strconv.Atoi(input)
		if err == nil && val >= 0 {
			return val
		}
		fmt.Println("[-] Пожалуйста, введите корректное положительное число.")
	}
}
