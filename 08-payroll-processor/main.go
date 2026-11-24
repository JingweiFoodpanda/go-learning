package main

import "fmt"

type Payable interface {
	Calculate() float64 // monthly pay
	fmt.Stringer        // this is the better shortcut for String() string
}

type SalariedEmployee struct {
	Name         string
	AnnualSalary float64
}

func (s SalariedEmployee) Calculate() float64 {
	return s.AnnualSalary / 12.0
}

func (s SalariedEmployee) String() string {
	return fmt.Sprintf("SalariedEmployee %s with annual $%.2f", s.Name, s.AnnualSalary)
}

type HourlyEmployee struct {
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (h HourlyEmployee) Calculate() float64 {
	return h.HourlyRate * h.HoursWorked
}

func (h HourlyEmployee) String() string {
	return fmt.Sprintf("HourlyEmployee %s with $%.2f, hours: %.1f", h.Name, h.HourlyRate, h.HoursWorked)
}

func PrintEmployeeSummary[P fmt.Stringer](employee P) {
	fmt.Printf("Employee Summary:\n%s\n", employee)
}

func ProcessPayroll(employees []Payable) {
	fmt.Println("Processing Payroll")
	total := 0.0
	for _, employee := range employees {
		PrintEmployeeSummary(employee)
		pay := employee.Calculate()
		fmt.Printf("Pay: %.2f\n", pay)
		total += pay
	}
	fmt.Printf("Total: %.2f\n", total)
}

func main() {
	fmt.Println("Starting")

	SalariedEmployee := SalariedEmployee{Name: "john", AnnualSalary: 72000.00}
	HourlyEmployee := HourlyEmployee{Name: "doe", HourlyRate: 25.00, HoursWorked: 150.0}

	payrollList := []Payable{SalariedEmployee, HourlyEmployee}
	ProcessPayroll(payrollList)

}
