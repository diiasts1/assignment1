package company

import "fmt"

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Full-time | ID: %d | Name: %s | Salary: %.2f", e.ID, e.Name, e.MonthlySalary)
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Part-time | ID: %d | Name: %s | Rate: %.2f | Hours: %.1f", e.ID, e.Name, e.HourlyRate, e.HoursWorked)
}

type Company struct {
	Employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{Employees: make(map[uint64]Employee)}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	_, ok := c.Employees[id]
	if ok {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.Employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	for _, e := range c.Employees {
		fmt.Println(e.GetDetails())
	}
}

func ShowCompany() {
	c := NewCompany()
	fmt.Println("\n=== Company ===")

	err := c.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Aliya", MonthlySalary: 500000})
	if err != nil {
		fmt.Println("Error:", err)
	}
	err = c.AddEmployee(2, PartTimeEmployee{ID: 2, Name: "Arman", HourlyRate: 3000, HoursWorked: 40})
	if err != nil {
		fmt.Println("Error:", err)
	}
	// same ID again, must give an error
	err = c.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Dana", MonthlySalary: 400000})
	if err != nil {
		fmt.Println("Error:", err)
	}

	c.ListEmployees()
}
