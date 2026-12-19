# DECISIONS

## 1. Why map in Library and slice in BankAccount
In library.go I keep books in map[string]Book where key is the book ID. In AddBook, BorrowBook
and ReturnBook I always look for a book by ID, so with map I just write l.Books[id] and get it
fast. In bank.go Transactions is []string because it is a history, order is important and I only
add new ones to the end. If I use slice for books, I need a for loop every time to find a book.
If I use map for transactions, the history will print in random order, because map has no order.

## 2. Pointer receiver
My Deposit method in bank.go has pointer receiver: func (a *BankAccount) Deposit.
It changes a.Balance and adds to a.Transactions. If I write (a BankAccount) without *, Go gives
the method a copy of the account, so the copy changes but my real account does not.
I tested it: I removed *, made deposit 100, and Balance still showed 0.00. Then I put * back.

## 3. How ListEmployees works
In company.go Company has map[uint64]Employee. Employee is an interface with only one method
GetDetails(). FullTimeEmployee and PartTimeEmployee both have this method, so I can put both
in one map. ListEmployees does not check the type, it just calls e.GetDetails() in a loop.
Go calls the right method by itself, so full-time shows salary and part-time shows rate and hours.

## 4. Change request: books in the order they were added
Map does not remember order, so I would add Order []string to the Library struct.
In AddBook I would add l.Order = append(l.Order, b.ID) after saving the book.
In ListAvailableBooks I would loop over l.Order (not the map), take l.Books[id] and add it to
the result if IsBorrowed is false. I keep the map too, because search by ID is still needed.

## 5. Checkpoint
I did a self-check, I did not swap with a classmate.
- go run . works, go vet ./... shows nothing.
- Library: adding B1 two times gives "book with ID B1 already exists", borrowing B7 gives "book B7 not found".
- Shapes: triangle 3-4-5 shows area 6.00 and perimeter 12.00.
- Bank: deposit 0 and withdraw more than balance give errors, history shows only good operations.
- Clearest name: ListAvailableBooks, it says what it does. Least clear: ok in AddBook,
  it is not clear what is ok.
After this I renamed ok to exists in AddBook, BorrowBook and ReturnBook.
