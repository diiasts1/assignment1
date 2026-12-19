# Assignment 1 - Go Basics

This is my first assignment for Advanced Programming 1.
There are 4 small programs: Library, Shapes, Company and Bank.

## How to run

Open terminal in the assignment1 folder and write:

```
go run .
```

Then you see the menu:

```
1. Library  2. Shapes  3. Company  4. Bank  0. Exit
```

Write a number and press Enter.

## 1. Library

Here you can add books, borrow them, return them and see free books.

```
=== Library ===
1. Add book  2. Borrow  3. Return  4. List available  0. Back
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
> 1
ID: B1
Title: Test
Author: Test
Error: book with ID B1 already exists
> 2
ID: B7
Error: book B7 not found
> 4
B1 - The Go Programming Language by Donovan
> 0
```

## 2. Shapes

It just prints area and perimeter of 4 shapes.

```
=== Shapes ===
Rectangle  area:  12.00  perimeter:  14.00
Circle     area:   3.14  perimeter:   6.28
Square     area:   4.00  perimeter:   8.00
Triangle   area:   6.00  perimeter:  12.00
```

## 3. Company

It adds 2 employees, then tries to add one more with the same ID (error), and prints all.

```
=== Company ===
Error: employee with ID 1 already exists
Full-time | ID: 1 | Name: Aliya | Salary: 500000.00
Part-time | ID: 2 | Name: Arman | Rate: 3000.00 | Hours: 40.0
```

The order of employees can be different, because map has no order.

## 4. Bank

Here you can put money, take money, see balance and history.

```
=== Bank ===
1. Deposit  2. Withdraw  3. Balance  4. History  0. Back
> 1
Amount: 0
Error: amount must be greater than 0
> 2
Amount: 50
Error: not enough money, balance is 0.00
> 1
Amount: 100
Done.
> 2
Amount: 30
Done.
> 4
1 Deposit +100.00
2 Withdraw -30.00
> 3
Balance: 70.00
> 0
```
