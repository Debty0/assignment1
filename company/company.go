package company

import (
	"errors"
	"fmt"
)

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Full-Time: ID=%d, Name=%s, Salary=%.2f", e.ID, e.Name, e.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Part-Time: ID=%d, Name=%s, Rate=%.2f, Hours=%.1f", e.ID, e.Name, e.HourlyRate, e.HoursWorked)
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		employees: make(map[uint64]Employee),
	}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return errors.New("employee with this ID already exists")
	}
	c.employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	if len(c.employees) == 0 {
		fmt.Println("No employees.")
		return
	}
	for _, e := range c.employees {
		fmt.Println(e.GetDetails())
	}
}

func RunMenu(c *Company) {
	var choice string

	for {
		fmt.Println("\nCompany")
		fmt.Println("1. Add Full-Time  2. Add Part-Time  3. List Employees  0. Back")
		fmt.Print("> ")
		fmt.Scan(&choice)

		switch choice {
		case "1":
			var id uint64
			var name string
			var salary float64

			fmt.Print("ID: ")
			fmt.Scan(&id)
			fmt.Print("Name: ")
			fmt.Scan(&name)
			fmt.Print("Monthly Salary: ")
			fmt.Scan(&salary)

			emp := FullTimeEmployee{ID: id, Name: name, MonthlySalary: salary}
			err := c.AddEmployee(id, emp)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Employee added.")
			}

		case "2":
			var id uint64
			var name string
			var rate float64
			var hours float64

			fmt.Print("ID: ")
			fmt.Scan(&id)
			fmt.Print("Name: ")
			fmt.Scan(&name)
			fmt.Print("Hourly Rate: ")
			fmt.Scan(&rate)
			fmt.Print("Hours Worked: ")
			fmt.Scan(&hours)

			emp := PartTimeEmployee{ID: id, Name: name, HourlyRate: rate, HoursWorked: hours}
			err := c.AddEmployee(id, emp)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Employee added.")
			}

		case "3":
			c.ListEmployees()

		case "0":
			return

		default:
			fmt.Println("Invalid option.")
		}
	}
}
